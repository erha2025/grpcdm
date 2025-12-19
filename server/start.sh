#!/bin/bash

# 多实例gRPC服务启动脚本

set -e

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 日志函数
log_info() {
    echo -e "${GREEN}[INFO]${NC} $1"
}

log_warn() {
    echo -e "${YELLOW}[WARN]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# 检查etcd是否运行
check_etcd() {
    log_info "检查etcd服务状态..."
    if ! pgrep -f "etcd" > /dev/null; then
        log_error "etcd服务未运行，请先启动etcd"
        echo "启动etcd命令: etcd"
        exit 1
    fi
    log_info "etcd服务正常运行"
}

# 启动单个服务实例
start_instance() {
    local config_file=$1
    local instance_id=$2
    local port=$3
    
    log_info "启动服务实例 $instance_id (端口: $port)..."
    
    # 构建完整的地址
    local listen_addr="127.0.0.1:$port"
    
    # 构建命令
    cmd="go run server.go -f $config_file -p $listen_addr -i $instance_id"
    
    # 在后台启动服务
    nohup $cmd > logs/${instance_id}.log 2>&1 &
    local pid=$!
    
    # 保存PID
    echo $pid > pids/${instance_id}.pid
    
    log_info "实例 $instance_id 已启动，PID: $pid"
}

# 停止单个服务实例
stop_instance() {
    local instance_id=$1
    local pid_file="pids/${instance_id}.pid"
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if kill -0 "$pid" 2>/dev/null; then
            log_info "停止实例 $instance_id (PID: $pid)..."
            kill "$pid"
            rm "$pid_file"
            log_info "实例 $instance_id 已停止"
        else
            log_warn "实例 $instance_id 的进程 $pid 不存在，清理PID文件"
            rm "$pid_file"
        fi
    else
        log_warn "未找到实例 $instance_id 的PID文件"
    fi
}

# 检查服务实例状态
check_instance_status() {
    local instance_id=$1
    local pid_file="pids/${instance_id}.pid"
    
    if [ -f "$pid_file" ]; then
        local pid=$(cat "$pid_file")
        if kill -0 "$pid" 2>/dev/null; then
            echo -e "${GREEN}运行中${NC} (PID: $pid)"
        else
            echo -e "${RED}已停止${NC} (PID文件存在但进程不存在)"
        fi
    else
        echo -e "${RED}已停止${NC} (无PID文件)"
    fi
}

# 显示帮助信息
show_help() {
    echo "用法: $0 [命令] [参数]"
    echo ""
    echo "命令:"
    echo "  start [instance]    启动服务实例 (instance可选: 1,2,3 或 all)"
    echo "  stop [instance]     停止服务实例 (instance可选: 1,2,3 或 all)"
    echo "  restart [instance]  重启服务实例 (instance可选: 1,2,3 或 all)"
    echo "  status              查看所有服务实例状态"
    echo "  logs [instance]     查看服务实例日志 (instance可选: 1,2,3)"
    echo "  clean               清理日志和PID文件"
    echo "  help                显示帮助信息"
    echo ""
    echo "示例:"
    echo "  $0 start all        # 启动所有服务实例"
    echo "  $0 start 1          # 启动实例1"
    echo "  $0 stop all         # 停止所有服务实例"
    echo "  $0 status           # 查看状态"
}

# 创建必要的目录
create_dirs() {
    mkdir -p logs pids
}

# 主函数
main() {
    cd "$(dirname "$0")"
    
    case "$1" in
        start)
            check_etcd
            create_dirs
            
            if [ "$2" = "all" ] || [ -z "$2" ]; then
                start_instance "etc/greet-server.yaml" "server-1" "8080"
                sleep 1
                start_instance "etc/greet-server-2.yaml" "server-2" "8081"
                sleep 1
                start_instance "etc/greet-server-3.yaml" "server-3" "8082"
            elif [ "$2" = "1" ]; then
                start_instance "etc/greet-server.yaml" "server-1" "8080"
            elif [ "$2" = "2" ]; then
                start_instance "etc/greet-server-2.yaml" "server-2" "8081"
            elif [ "$2" = "3" ]; then
                start_instance "etc/greet-server-3.yaml" "server-3" "8082"
            else
                log_error "无效的实例ID: $2"
                show_help
                exit 1
            fi
            ;;
        stop)
            if [ "$2" = "all" ] || [ -z "$2" ]; then
                stop_instance "server-1"
                stop_instance "server-2"
                stop_instance "server-3"
            elif [ "$2" = "1" ]; then
                stop_instance "server-1"
            elif [ "$2" = "2" ]; then
                stop_instance "server-2"
            elif [ "$2" = "3" ]; then
                stop_instance "server-3"
            else
                log_error "无效的实例ID: $2"
                show_help
                exit 1
            fi
            ;;
        restart)
            $0 stop "$2"
            sleep 2
            $0 start "$2"
            ;;
        status)
            echo "服务实例状态:"
            echo "============="
            echo "server-1 (8080): $(check_instance_status server-1)"
            echo "server-2 (8081): $(check_instance_status server-2)"
            echo "server-3 (8082): $(check_instance_status server-3)"
            ;;
        logs)
            if [ "$2" = "1" ]; then
                tail -f logs/server-1.log
            elif [ "$2" = "2" ]; then
                tail -f logs/server-2.log
            elif [ "$2" = "3" ]; then
                tail -f logs/server-3.log
            else
                log_error "无效的实例ID: $2"
                show_help
                exit 1
            fi
            ;;
        clean)
            log_info "清理日志和PID文件..."
            rm -rf logs pids
            log_info "清理完成"
            ;;
        help|--help|-h)
            show_help
            ;;
        *)
            log_error "未知命令: $1"
            show_help
            exit 1
            ;;
    esac
}

# 执行主函数
main "$@"
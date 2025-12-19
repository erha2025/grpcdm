# gRPC分布式服务管理系统

基于etcd的gRPC分布式服务注册发现系统，支持多实例部署、负载均衡、健康检查和故障恢复。

## 🚀 项目特性

- **服务注册与发现**: 基于etcd的自动服务注册和动态发现
- **多实例管理**: 支持同一服务的多个实例部署和管理
- **负载均衡**: 加权随机负载均衡算法，支持自定义权重
- **健康检查**: 基于etcd租约机制的健康检查和自动故障恢复
- **配置管理**: YAML配置文件 + 命令行参数覆盖
- **优雅关闭**: 支持服务优雅关闭和资源清理

## 📁 项目结构

```
grpcdm/
├── server/                    # 服务端
│   ├── server.go              # gRPC服务器主程序
│   ├── start.sh               # 服务启动脚本
│   ├── etc/                   # 配置文件目录
│   │   ├── greet-server.yaml      # 实例1配置
│   │   ├── greet-server-2.yaml    # 实例2配置
│   │   └── greet-server-3.yaml    # 实例3配置
│   ├── logs/                  # 日志文件目录
│   └── pids/                  # PID文件目录
├── client/                    # 客户端
│   ├── client.go              # gRPC客户端，包含服务发现和负载均衡
│   └── etc/                   # 客户端配置目录
├── greet/                     # 生成的gRPC代码
│   ├── greet.pb.go
│   └── greet_grpc.pb.go
├── greet.proto                # gRPC协议定义
├── go.mod                     # Go模块定义
├── go.sum                     # Go依赖锁定
├── README.md                  # 项目说明文档
├── DEPLOYMENT.md              # 部署指南
└── TEST_REPORT.md             # 测试报告
```

## 🛠️ 环境要求

- Go 1.19+
- etcd 3.5+
- macOS/Linux

## 🚀 快速开始

### 1. 安装依赖

```bash
# 安装etcd (macOS)
brew install etcd

# 启动etcd
etcd
```

### 2. 启动服务集群

```bash
cd grpcdm/server

# 启动所有服务实例
./start.sh start all

# 或者启动单个实例
./start.sh start 1    # 启动实例1 (端口8080)
./start.sh start 2    # 启动实例2 (端口8081)
./start.sh start 3    # 启动实例3 (端口8082)
```

### 3. 查看服务状态

```bash
# 查看所有实例状态
./start.sh status

# 查看etcd中的服务注册
etcdctl get /services/greet.rpc --prefix
```

### 4. 测试客户端

```bash
cd grpcdm/client

# 运行客户端 (自动服务发现和负载均衡)
go run client.go

# 多次测试查看负载均衡效果
for i in {1..10}; do echo "=== 测试 $i ==="; go run client.go; done
```

## ⚙️ 配置说明

### 服务实例配置

#### 实例1配置 (greet-server.yaml)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8080
Etcd:
  Hosts:
    - localhost:2379
  Key: greet.rpc
InstanceId: server-1
Weight: 1
LeaseTTL: 10
```

#### 实例2配置 (greet-server-2.yaml)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8081
Etcd:
  Hosts:
    - localhost:2379
  Key: greet.rpc
InstanceId: server-2
Weight: 1
LeaseTTL: 10
```

#### 实例3配置 (greet-server-3.yaml)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8082
Etcd:
  Hosts:
    - localhost:2379
  Key: greet.rpc
InstanceId: server-3
Weight: 2  # 更高权重
LeaseTTL: 10
```

### 配置参数说明

| 参数 | 说明 | 示例 |
|------|------|------|
| Name | 服务名称 | greet.rpc |
| ListenOn | 监听地址 | 127.0.0.1:8080 |
| Etcd.Hosts | etcd地址列表 | ["localhost:2379"] |
| Etcd.Key | 服务注册键前缀 | greet.rpc |
| InstanceId | 实例唯一标识 | server-1 |
| Weight | 负载均衡权重 | 1 |
| LeaseTTL | 租约TTL(秒) | 10 |

## 🔧 管理命令

### 服务管理

```bash
# 启动服务
./start.sh start [1|2|3|all]    # 启动指定实例或全部

# 停止服务
./start.sh stop [1|2|3|all]     # 停止指定实例或全部

# 重启服务
./start.sh restart [1|2|3|all]  # 重启指定实例或全部

# 查看状态
./start.sh status               # 查看所有实例状态

# 查看日志
./start.sh logs [1|2|3]         # 查看指定实例日志

# 清理文件
./start.sh clean                # 清理日志和PID文件
```

### etcd操作

```bash
# 查看所有注册的服务
etcdctl get /services/greet.rpc --prefix

# 查看特定服务实例
etcdctl get /services/greet.rpc/127.0.0.1:8080

# 删除服务实例
etcdctl del /services/greet.rpc/127.0.0.1:8080

# 监听服务变化
etcdctl watch /services/greet.rpc --prefix
```

## 🏗️ 架构设计

### 服务注册流程

1. 服务启动时连接etcd
2. 创建租约(Lease)并设置TTL
3. 将服务信息注册到etcd
4. 启动租约续期goroutine
5. 服务关闭时撤销租约

### 服务发现流程

1. 客户端从etcd获取所有服务实例
2. 解析实例信息(地址、权重等)
3. 根据权重选择实例
4. 建立gRPC连接
5. 发起RPC调用

### 负载均衡算法

采用加权随机算法：
- 根据权重构建选择区间
- 在总权重范围内生成随机数
- 根据随机数位置选择对应实例

示例：3个实例权重分别为1:1:2
- 实例1: [0,1) - 25%概率
- 实例2: [1,2) - 25%概率  
- 实例3: [2,4) - 50%概率

## 🔍 监控和故障排查

### 日志查看

```bash
# 查看指定实例日志
tail -f logs/server-1.log
tail -f logs/server-2.log
tail -f logs/server-3.log
```

### 常见问题

1. **服务启动失败**
   ```bash
   # 检查端口占用
   lsof -i :8080
   
   # 检查etcd连接
   etcdctl endpoint health
   ```

2. **服务注册失败**
   ```bash
   # 查看服务日志
   cat logs/server-1.log | grep ERROR
   
   # 检查etcd权限
   etcdctl role list
   ```

3. **负载均衡不均**
   - 检查各实例权重配置
   - 增加测试样本数量
   - 查看etcd中的实例注册信息

## 📊 性能指标

| 指标 | 数值 | 说明 |
|------|------|------|
| 服务发现响应时间 | < 50ms | etcd查询延迟 |
| gRPC请求响应时间 | < 10ms | 本地网络延迟 |
| 租约续期间隔 | 3秒 | 续保频率 |
| 租约TTL | 10秒 | 故障检测时间 |
| 支持实例数 | 无限制 | 取决于etcd性能 |

## 🚀 生产部署建议

### 1. 高可用部署

- etcd集群部署(3节点以上)
- 服务实例跨主机部署
- 配置合理的TTL和续期间隔

### 2. 性能优化

- 调整etcd连接池大小
- 使用连接池管理gRPC连接
- 实现服务预热机制

### 3. 监控告警

- 监控服务实例数量变化
- 监控租约续期失败率
- 设置服务可用性告警

## 📝 更新日志

### v1.0.0 (2025-12-19)
- ✅ 基础gRPC服务注册发现功能
- ✅ 多实例部署和管理
- ✅ 加权负载均衡算法
- ✅ 基于etcd租约的健康检查
- ✅ 完整的服务管理脚本
- ✅ 配置文件和命令行参数支持
- ✅ 优雅关闭和资源清理

## 🤝 贡献指南

1. Fork 项目
2. 创建特性分支
3. 提交更改
4. 推送到分支
5. 创建 Pull Request

## 📄 许可证

MIT License

---

**注意**: 这是一个演示项目，生产环境使用请根据实际需求进行安全性和性能优化。
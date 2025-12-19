# gRPC服务多实例部署文档

## 概述

本文档介绍如何部署和管理基于etcd服务发现的gRPC多实例集群。该系统支持：
- 多服务实例自动注册到etcd
- 客户端负载均衡
- 服务实例权重配置
- 实例健康检查和故障转移

## 架构设计

```
┌─────────────┐    ┌─────────────┐    ┌─────────────┐
│   Client    │    │   Client    │    │   Client    │
└──────┬──────┘    └──────┬──────┘    └──────┬──────┘
       │                  │                  │
       └──────────────────┼──────────────────┘
                          │
                  ┌───────┴───────┐
                  │     etcd       │
                  │  服务注册中心   │
                  └───────┬───────┘
                          │
        ┌─────────────────┼─────────────────┐
        │                 │                 │
┌───────┴───────┐ ┌───────┴───────┐ ┌───────┴───────┐
│  Server-1     │ │  Server-2     │ │  Server-3     │
│  (8080)       │ │  (8081)       │ │  (8082)       │
│  Weight: 1    │ │  Weight: 1    │ │  Weight: 2    │
└───────────────┘ └───────────────┘ └───────────────┘
```

## 快速开始

### 1. 环境准备

确保已安装：
- Go 1.19+
- etcd 3.5+

### 2. 启动etcd

```bash
# 启动etcd服务
etcd

# 或者指定配置
etcd --listen-client-urls=http://0.0.0.0:2379 --advertise-client-urls=http://localhost:2379
```

### 3. 启动gRPC服务实例

```bash
# 进入服务目录
cd server

# 启动所有服务实例
./start.sh start all

# 启动单个实例
./start.sh start 1  # 启动实例1
./start.sh start 2  # 启动实例2
./start.sh start 3  # 启动实例3
```

### 4. 验证服务注册

```bash
# 查询etcd中的服务
cd client
go run query.go
```

预期输出：
```
当前注册的服务:
/services/greet.rpc/127.0.0.1:8080
/services/greet.rpc/127.0.0.1:8081
/services/greet.rpc/127.0.0.1:8082

服务 greet.rpc 的实例:
127.0.0.1:8080
127.0.0.1:8081
127.0.0.1:8082
```

### 5. 测试客户端负载均衡

```bash
# 多次运行客户端观察负载均衡效果
cd client
for i in {1..10}; do
    echo "第 $i 次调用:"
    go run client.go
    echo "---"
done
```

## 配置说明

### 服务实例配置

每个服务实例都有独立的配置文件：

#### server-1 (8080端口)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8080
Etcd:
  Endpoints:
    - localhost:2379
  DialTimeout: 5s
  LeaseTTL: 10
InstanceId: server-1
Weight: 1
```

#### server-2 (8081端口)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8081
Etcd:
  Endpoints:
    - localhost:2379
  DialTimeout: 5s
  LeaseTTL: 10
InstanceId: server-2
Weight: 1
```

#### server-3 (8082端口)
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8082
Etcd:
  Endpoints:
    - localhost:2379
  DialTimeout: 5s
  LeaseTTL: 10
InstanceId: server-3
Weight: 2
```

### 配置参数说明

| 参数 | 说明 | 默认值 |
|------|------|--------|
| Name | 服务名称 | greet.rpc |
| ListenOn | 监听地址 | 127.0.0.1:8080 |
| Etcd.Endpoints | etcd集群地址 | localhost:2379 |
| Etcd.DialTimeout | etcd连接超时 | 5s |
| Etcd.LeaseTTL | 服务租约TTL | 10s |
| InstanceId | 实例唯一标识 | server-1 |
| Weight | 负载均衡权重 | 1 |

## 管理命令

### 启动脚本使用

```bash
# 查看帮助
./start.sh help

# 启动服务
./start.sh start all      # 启动所有实例
./start.sh start 1        # 启动实例1
./start.sh start 2        # 启动实例2
./start.sh start 3        # 启动实例3

# 停止服务
./start.sh stop all       # 停止所有实例
./start.sh stop 1         # 停止实例1

# 重启服务
./start.sh restart all    # 重启所有实例
./start.sh restart 1      # 重启实例1

# 查看状态
./start.sh status

# 查看日志
./start.sh logs 1         # 查看实例1日志
./start.sh logs 2         # 查看实例2日志

# 清理文件
./start.sh clean          # 清理日志和PID文件
```

### 手动启动单个实例

```bash
# 使用配置文件启动
go run server.go -c etc/greet-server.yaml

# 指定参数启动
go run server.go -p 8080 -i server-1

# 组合使用
go run server.go -c etc/greet-server.yaml -p 8081 -i server-2
```

## 负载均衡策略

### 权重轮询算法

客户端实现了基于权重的随机选择算法：

1. **权重计算**: 所有实例权重之和为总权重
2. **随机选择**: 在[0, 总权重)范围内生成随机数
3. **实例选择**: 遍历实例，累加权重直到超过随机数

### 示例

假设有3个实例：
- server-1: 权重1
- server-2: 权重1  
- server-3: 权重2

总权重为4，选择概率：
- server-1: 25%
- server-2: 25%
- server-3: 50%

## 监控和故障处理

### 服务健康检查

etcd通过租约机制自动检查服务健康：
- 服务实例每10秒续租一次
- 如果实例宕机，租约自动失效
- etcd自动删除失效的服务注册信息

### 日志管理

每个服务实例的日志存储在 `logs/` 目录：
- `logs/server-1.log` - 实例1日志
- `logs/server-2.log` - 实例2日志
- `logs/server-3.log` - 实例3日志

### 故障转移

当某个实例宕机时：
1. etcd自动清理失效实例的注册信息
2. 客户端下次请求时自动排除失效实例
3. 请求自动路由到健康实例

## 扩展部署

### 添加新实例

1. **创建配置文件**:
```bash
cp etc/greet-server.yaml etc/greet-server-4.yaml
```

2. **修改配置**:
```yaml
Name: greet.rpc
ListenOn: 127.0.0.1:8083
InstanceId: server-4
Weight: 1
```

3. **启动实例**:
```bash
go run server.go -c etc/greet-server-4.yaml -p 8083 -i server-4
```

### 多机部署

1. **修改etcd配置**:
```yaml
Etcd:
  Endpoints:
    - etcd1:2379
    - etcd2:2379
    - etcd3:2379
```

2. **修改监听地址**:
```yaml
ListenOn: 0.0.0.0:8080  # 监听所有接口
```

3. **防火墙配置**:
确保gRPC端口和etcd端口在网络中可访问。

## 性能优化

### etcd优化

```bash
# 增加etcd连接数
etcd --max-request-bytes=10485760 --max-concurrent-streams=1000
```

### gRPC优化

```go
// 在客户端连接配置中添加
conn, err := grpc.Dial(address, 
    grpc.WithTransportCredentials(insecure.NewCredentials()),
    grpc.WithKeepaliveParams(keepalive.ClientParameters{
        Time:                10 * time.Second,
        Timeout:             3 * time.Second,
        PermitWithoutStream: true,
    }),
)
```

## 故障排查

### 常见问题

1. **服务注册失败**
   - 检查etcd是否运行
   - 检查网络连接
   - 检查配置文件格式

2. **客户端连接失败**
   - 检查服务实例是否启动
   - 检查端口是否被占用
   - 检查防火墙设置

3. **负载均衡不生效**
   - 检查权重配置
   - 检查服务实例数量
   - 查看客户端日志

### 调试命令

```bash
# 查看etcd中的服务注册
etcdctl get --prefix /services/

# 查看etcd成员状态
etcdctl member list

# 检查端口占用
lsof -i :8080
lsof -i :8081
lsof -i :8082
```

## 生产环境建议

1. **etcd集群**: 部署3个或5个etcd节点组成集群
2. **服务监控**: 集成Prometheus监控服务状态
3. **日志收集**: 使用ELK或类似系统收集日志
4. **容器化**: 使用Docker或Kubernetes部署
5. **安全配置**: 启用TLS加密和认证

## 总结

该多实例部署方案提供了：
- ✅ 高可用性：多实例冗余
- ✅ 负载均衡：权重分配流量
- ✅ 自动发现：etcd服务注册
- ✅ 故障转移：自动剔除故障节点
- ✅ 易于管理：脚本化运维
- ✅ 可扩展性：支持动态添加实例

通过这套方案，可以构建生产级的gRPC微服务集群。
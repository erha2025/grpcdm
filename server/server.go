package main

import (
	"context"
	"flag"
	"fmt"
	"grpcdm/greet"
	"log"
	"time"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/zrpc"
	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
)

// Config 服务器配置结构
type Config struct {
	zrpc.RpcServerConf
	InstanceId string `json:",default=server-1"`
	Weight     int    `json:",default=1"`
	LeaseTTL   int    `json:",default=10"`
}

func main() {
	// 命令行参数
	var configFile = flag.String("f", "etc/greet-server.yaml", "配置文件路径")
	var port = flag.String("p", "", "服务端口，会覆盖配置文件中的ListenOn")
	var instanceId = flag.String("i", "", "实例ID，会覆盖配置文件中的InstanceId")
	flag.Parse()

	// 加载配置
	var config Config
	conf.MustLoad(*configFile, &config)

	// 命令行参数覆盖配置文件
	if *port != "" {
		config.ListenOn = *port
	}
	if *instanceId != "" {
		config.InstanceId = *instanceId
	}

	// 创建etcd客户端，使用RpcServerConf中的etcd配置
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   config.Etcd.Hosts,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		log.Fatalf("连接etcd失败: %v", err)
	}
	defer etcdClient.Close()

	// 服务注册到etcd
	serviceName := config.Name
	serviceAddr := config.ListenOn
	// 确保地址格式正确，如果只有端口号则添加默认IP
	if len(serviceAddr) > 0 && serviceAddr[0] == ':' {
		serviceAddr = "127.0.0.1" + serviceAddr
	}
	serviceKey := fmt.Sprintf("/services/%s/%s", serviceName, serviceAddr)

	// 将元数据转换为JSON字符串
	metadataJSON := fmt.Sprintf(`{"instanceId":"%s","weight":%d,"startTime":"%s"}`,
		config.InstanceId, config.Weight, time.Now().Format(time.RFC3339))

	// 创建租约
	lease, err := etcdClient.Grant(context.Background(), int64(config.LeaseTTL))
	if err != nil {
		log.Fatalf("创建租约失败: %v", err)
	}

	// 注册服务，包含元数据
	_, err = etcdClient.Put(context.Background(), serviceKey, metadataJSON, clientv3.WithLease(lease.ID))
	if err != nil {
		log.Fatalf("注册服务到etcd失败: %v", err)
	}

	// 续租
	ch, kaerr := etcdClient.KeepAlive(context.Background(), lease.ID)
	if kaerr != nil {
		log.Fatalf("续租失败: %v", kaerr)
	}

	// 启动续租协程
	go func() {
		for ka := range ch {
			log.Printf("实例 %s 续租成功, TTL: %d", config.InstanceId, ka.TTL)
		}
	}()

	log.Printf("服务实例 %s 已注册到etcd: %s -> %s", config.InstanceId, serviceKey, metadataJSON)

	s := zrpc.MustNewServer(config.RpcServerConf, func(server *grpc.Server) {
		greet.RegisterGreetServer(server, &exampleServer{instanceId: config.InstanceId})
	})

	defer s.Stop()
	log.Printf("gRPC服务实例 %s 启动在: %s", config.InstanceId, config.ListenOn)
	s.Start()
}

type exampleServer struct {
	greet.UnimplementedGreetServer
	instanceId string
}

func (e *exampleServer) Ping(ctx context.Context, request *greet.Request) (*greet.Response, error) {
	// 返回包含实例ID的响应
	return &greet.Response{
		Pong: fmt.Sprintf("Hello from instance: %s", e.instanceId),
	}, nil
}

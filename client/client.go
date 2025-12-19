package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math/rand"
	"time"

	"grpcdm/greet"

	clientv3 "go.etcd.io/etcd/client/v3"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ServiceInstance 服务实例信息
type ServiceInstance struct {
	InstanceId string `json:"instanceId"`
	Weight     int    `json:"weight"`
	StartTime  string `json:"startTime"`
	Address    string `json:"address"`
}

// 从etcd发现服务地址，支持负载均衡
func discoverServices(serviceName string) ([]ServiceInstance, error) {
	// 创建etcd客户端
	etcdClient, err := clientv3.New(clientv3.Config{
		Endpoints:   []string{"localhost:2379"},
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("连接etcd失败: %v", err)
	}
	defer etcdClient.Close()

	// 从etcd获取服务地址
	serviceKey := fmt.Sprintf("/services/%s/", serviceName)
	resp, err := etcdClient.Get(context.Background(), serviceKey, clientv3.WithPrefix())
	log.Println(`resp:`, resp)
	if err != nil {
		return nil, fmt.Errorf("查询服务失败: %v", err)
	}

	if len(resp.Kvs) == 0 {
		return nil, fmt.Errorf("未找到服务 %s", serviceName)
	}

	var instances []ServiceInstance
	for _, kv := range resp.Kvs {
		// 解析服务元数据
		var metadata ServiceInstance
		if err := json.Unmarshal(kv.Value, &metadata); err != nil {
			// 如果解析失败，使用默认值
			metadata = ServiceInstance{
				Address: string(kv.Key),
				Weight:  1,
			}
		} else {
			// 从key中提取地址
			keyStr := string(kv.Key)
			// 提取地址部分：/services/greet.rpc/127.0.0.1:8080 -> 127.0.0.1:8080
			parts := fmt.Sprintf("/services/%s/", serviceName)
			if len(keyStr) > len(parts) {
				metadata.Address = keyStr[len(parts):]
			}
		}
		instances = append(instances, metadata)
	}

	return instances, nil
}

// 根据权重选择服务实例
func selectInstanceByWeight(instances []ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}
	if len(instances) == 1 {
		return &instances[0]
	}

	// 计算总权重
	totalWeight := 0
	for _, instance := range instances {
		totalWeight += instance.Weight
	}

	// 随机选择
	rand.Seed(time.Now().UnixNano())
	random := rand.Intn(totalWeight)

	// 根据权重选择实例
	currentWeight := 0
	for _, instance := range instances {
		currentWeight += instance.Weight
		if random < currentWeight {
			return &instance
		}
	}

	// 默认返回第一个
	return &instances[0]
}

func main() {
	serviceName := "greet.rpc"

	// 从etcd发现所有服务实例
	instances, err := discoverServices(serviceName)
	if err != nil {
		log.Fatalf("服务发现失败: %v", err)
	}

	fmt.Printf("发现 %d 个服务实例:\n", len(instances))
	for i, instance := range instances {
		fmt.Printf("  %d. %s (权重: %d, 实例ID: %s)\n", i+1, instance.Address, instance.Weight, instance.InstanceId)
	}

	// 根据权重选择服务实例
	selectedInstance := selectInstanceByWeight(instances)
	fmt.Printf("选择实例: %s\n", selectedInstance.Address)

	// 连接到gRPC服务
	conn, err := grpc.Dial(selectedInstance.Address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("连接gRPC服务失败: %v", err)
	}
	defer conn.Close()

	// 创建客户端
	client := greet.NewGreetClient(conn)

	// 调用服务
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	response, err := client.Ping(ctx, &greet.Request{})
	if err != nil {
		log.Fatalf("调用gRPC服务失败: %v", err)
	}

	fmt.Printf("gRPC服务响应: %s\n", response.Pong)
}

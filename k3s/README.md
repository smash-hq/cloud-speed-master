# CSM Cloud Speed Master - Kubernetes 部署配置

## 文件说明

```
k3s/
├── namespace.yaml           # 命名空间（必须首先应用）
├── gateway-console.yaml     # 网关服务部署 + NodePort Service（对外暴露 30060）
├── user-service.yaml        # 用户服务部署 + Headless Service
├── notify-service.yaml      # 通知服务部署 + Headless Service
├── billing-service.yaml     # 计费服务部署 + Headless Service
└── resource-service.yaml    # 资源服务部署 + Headless Service
```

## 快速部署

```bash
# 1. 创建命名空间
kubectl apply -f namespace.yaml

# 2. 部署所有服务
kubectl apply -f user-service.yaml
kubectl apply -f notify-service.yaml
kubectl apply -f billing-service.yaml
kubectl apply -f resource-service.yaml
kubectl apply -f gateway-console.yaml

# 或一次性部署所有
kubectl apply -f .
```

## 停止/删除服务

```bash
# 删除单个服务
kubectl delete -f gateway-console.yaml
kubectl delete -f resource-service.yaml
kubectl delete -f billing-service.yaml
kubectl delete -f notify-service.yaml
kubectl delete -f user-service.yaml

# 删除命名空间（会删除所有资源）
kubectl delete -f namespace.yaml
```

## 服务访问

### Gateway Console（对外）

- **NodePort**: 30060
- **访问地址**: `http://<节点IP>:30060`
- **健康检查**: `http://<节点IP>:30060/health`

### gRPC 服务（内部 DNS）

- **User Service**: `dns:///user-service.csm-system.svc.cluster.local:50051`
- **Notify Service**: `dns:///notify-service.csm-system.svc.cluster.local:50052`
- **Billing Service**: `dns:///billing-service.csm-system.svc.cluster.local:50053`
- **Resource Service**: `dns:///resource-service.csm-system.svc.cluster.local:50054`

## 常用命令

```bash
# 查看 Pod 状态
kubectl get pods -n csm-system

# 查看服务
kubectl get services -n csm-system

# 查看日志
kubectl logs -f deployment/gateway-console -n csm-system

# 进入容器
kubectl exec -it deployment/user-service -n csm-system -- /bin/sh
```

## 注意事项

1. **镜像构建**: 部署前需要自行构建 Docker 镜像并导入 K3s
2. **配置文件**: 所有服务的配置文件需要自行处理，部署文件不包含配置
3. **数据库配置**: 各服务需要确保 PostgreSQL/Redis 等外部依赖可访问
4. **端口占用**: 如果 30060 端口被占用，修改 gateway-console.yaml 中的 nodePort

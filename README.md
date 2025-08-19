# Tekton CI/CD 实现

该实现基于提供的 Jenkinsfile，使用 Tekton Pipeline 重构了整个 CI/CD 流程。

## 组件说明


### Tasks
- [task-pull-and-detect.yaml](task-pull-and-detect.yaml) - 拉取代码并检测修改的模块
- [task-build-apps.yaml](task-build-apps.yaml) - 编译程序
- [task-deploy-apps.yaml](task-deploy-apps.yaml) - 部署程序
- [task-dingtalk-notify.yaml](task-dingtalk-notify.yaml) - 发送钉钉通知

### Pipeline
- [pipeline.yaml](pipeline.yaml) - 编排整个 CI/CD 流程

### PipelineRun
- [pipeline-run.yaml](pipeline-run.yaml) - 执行流水线的示例

### Tekton Triggers
- [trigger-binding.yaml](trigger-binding.yaml) - 定义触发器绑定
- [trigger-template.yaml](trigger-template.yaml) - 定义触发模板
- [event-listener.yaml](event-listener.yaml) - 定义事件监听器
- [trigger-rbac.yaml](trigger-rbac.yaml) - 定义触发器相关的 RBAC 权限

### Secrets
- [gitlab-webhook-secret.yaml](gitlab-webhook-secret.yaml) - GitLab webhook验证密钥
- [gitlab-secret.yaml](gitlab-secret.yaml) - GitLab代码拉取凭证
- [dingtalk-secret.yaml](dingtalk-secret.yaml) - 钉钉机器人通知配置
- [ssh-keys-secret.yaml](ssh-keys-secret.yaml) - 各环境部署所需的SSH私钥

## 工作流程

1. **拉取代码和检测模块** - 从 Git 仓库拉取指定分支的代码，并检测需要构建的模块
2. **编译程序** - 使用 Go 1.23 编译检测到的模块
3. **部署程序** - 根据分支将编译好的程序部署到对应环境
4. **发送通知** - 向钉钉发送构建状态通知

## 部署和使用

1. 确保已安装 Tekton Pipelines：
   ```bash
   kubectl apply -f https://storage.googleapis.com/tekton-releases/pipeline/latest/release.yaml
   ```

2. 确保已安装 Tekton Triggers：
   ```bash
   kubectl apply -f https://storage.googleapis.com/tekton-releases/triggers/latest/release.yaml
   ```

3. 配置凭证信息：
   
   ### 配置GitLab webhook验证密钥：
   ```bash
   # 生成GitLab webhook secret token的base64编码:
   echo -n 'your_gitlab_webhook_secret_token' | base64
   
   # 将生成的base64编码值填入gitlab-webhook-secret.yaml文件中
   kubectl apply -f gitlab-webhook-secret.yaml
   ```
   
   ### 配置GitLab代码拉取凭证：
   ```bash
   # 生成GitLab用户名和密码的base64编码:
   echo -n 'your_gitlab_username' | base64
   echo -n 'your_gitlab_password' | base64
   
   # 将生成的base64编码值填入gitlab-secret.yaml文件中
   kubectl apply -f gitlab-secret.yaml
   ```
   
   ### 配置钉钉通知：
   ```bash
   # 创建钉钉webhook secret (替换占位符为实际的base64编码值)
   # 生成webhook url的base64编码:
   echo -n 'https://oapi.dingtalk.com/robot/send?access_token=your_token_here' | base64
   # 生成secret token的base64编码 (可选):
   echo -n 'your_secret_token_here' | base64
   
   # 将生成的base64编码值填入dingtalk-secret.yaml文件中
   kubectl apply -f dingtalk-secret.yaml
   ```
   
   ### 配置SSH私钥：
   ```bash
   # 生成SSH私钥的base64编码 (确保私钥文件存在):
   # Dev环境私钥
   cat /path/to/id_rsa_dev | base64 -w 0
   # Main环境私钥
   cat /path/to/id_rsa_main | base64 -w 0
   # Release环境私钥
   cat /path/to/id_rsa_release | base64 -w 0
   
   # 将生成的base64编码值填入ssh-keys-secret.yaml文件中
   kubectl apply -f ssh-keys-secret.yaml
   ```

4. 部署所有资源：
   ```bash
   kubectl apply -f task-pull-and-detect.yaml
   kubectl apply -f task-build-apps.yaml
   kubectl apply -f task-deploy-apps.yaml
   kubectl apply -f task-dingtalk-notify.yaml
   kubectl apply -f pipeline.yaml
   kubectl apply -f trigger-rbac.yaml
   kubectl apply -f trigger-binding.yaml
   kubectl apply -f trigger-template.yaml
   kubectl apply -f event-listener.yaml
   ```

5. 运行流水线（手动方式）：
   ```bash
   kubectl apply -f pipeline-run.yaml
   ```

6. 或者通过 webhook 触发（自动方式）：
   ```bash
   # 获取 EventListener 服务的入口
   kubectl get svc el-hbe-charge-listener
   
   # 配置 Git 仓库的 webhook，指向该服务
   ```

## Tekton Triggers 工作原理

1. **EventListener**: 监听外部事件（如 Git webhook）
2. **TriggerBinding**: 从事件中提取参数
3. **TriggerTemplate**: 使用提取的参数创建 PipelineRun

这实现了与 Jenkins 的 webhook 触发类似的自动化构建功能。

## 与 Jenkinsfile 的主要区别

1. **架构差异**：Tekton 是 Kubernetes 原生的 CI/CD 框架，所有组件都是 Kubernetes 资源
2. **工作空间**：使用 Kubernetes PVC 在任务间共享数据，而不是 Jenkins 的工作空间
3. **密钥管理**：使用 Kubernetes Secrets 管理敏感信息，而不是 Jenkins 凭据
4. **通知机制**：需要配置 Webhook 或其他方式来发送钉钉通知
5. **执行模式**：Tekton 是声明式流水线，而 Jenkinsfile 是脚本式流水线

## 注意事项

1. 部署任务中的 SSH 密钥需要通过 Kubernetes Secret 进行管理
2. 钉钉通知需要配置实际的 Webhook URL
3. 根据实际环境调整存储和网络配置
4. 可以通过 Tekton Triggers 实现 Git 事件触发
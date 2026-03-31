#### 示例：

log.Sugar.Info("xxx")  
log.Sugar.Error("xxx",err)
---
#### 打印至log   

DEBUG：调试信息，仅在开发环境使用。  
INFO：正常运行时的信息（如服务启动、请求处理）。  
WARN：警告（非错误但需注意的情况，如配置异常）。  
#### 打印至err_log

ERROR：错误（功能异常但不影响程序运行，如数据库连接失败）。  
FATAL：致命错误（程序必须终止，如初始化失败）。
---
#### 说明：

日志在main进程结束时会自动删除，无需手动删除。  
生产环境下将conf/config.yaml中log:env字段修改为prod  
TODO：部署脚本一键修改
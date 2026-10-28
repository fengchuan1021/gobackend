package main

import (
	"context"
	"log"
	"os"

	"gobackend/config"
	"gobackend/internal/database"
	"gobackend/internal/handler"
	"gobackend/internal/middleware"
	"gobackend/internal/model"
	"gobackend/internal/model/third"
	"gobackend/internal/scheduler"
	"gobackend/internal/screenlink"
	"gobackend/internal/udpserver"
	"gobackend/internal/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	// 根据 APP_ENV 加载 dev.env 或 product.env
	env := os.Getenv("APP_ENV")
	if env == "" {
		env = "dev"
	}

	if err := config.Load(env); err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	if err := database.InitMySQL(); err != nil {
		log.Fatalf("MySQL 连接失败: %v", err)
	}
	log.Println("MySQL 连接成功")
	// 自动迁移
	if err := database.DB.AutoMigrate(
		&model.ScriptCategory{},
		&model.Script{},
		&model.User{},
		&model.Device{},
		&model.Task{},
		&model.Application{},
		&model.Config{},
		&model.Log{},
		&model.TrickStoreConfig{},
		&model.UserActivateLog{},
		&third.QuNaTask{},
		&third.QuNaTaskSummary{},
		&model.Backup{},
		&model.Blacklist{},
		&model.DeviceGroup{},
		&model.Tag{},
		&model.PlanTask{},
		&model.PlanTaskItem{},
		&model.DevicePlanTask{},
		&model.QuestionAnswer{},
		&model.CrontabTask{},
		&model.DeviceUserProfile{},
		&model.GameKeywords{},
		&model.RedroidServer{},
	); err != nil {
		log.Fatalf("数据库迁移失败: %v", err)
	}
	database.CheckAndAddSuperAdmin()
	if err := database.InitRedis(); err != nil {
		log.Fatalf("Redis 连接失败: %v", err)
	}
	log.Println("Redis 连接成功")

	go scheduler.StartPlanTaskItemLeftRoundResetLoop(context.Background())
	go scheduler.StartCleanupOldTasksLoop(context.Background())
	//go scheduler.StartCleanupDroppedApkLoop(context.Background())

	gin.SetMode(config.Cfg.Server.Mode)
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
	r.POST("/receive", handler.Receive)

	// WebSocket
	wsHub := websocket.NewHub()
	websocket.DefaultHub = wsHub
	go wsHub.Run()
	r.GET("/ws", websocket.Handle(wsHub))
	screenHub := screenlink.NewHub()
	go screenHub.RunSweeper()
	r.GET("/screenlink", screenlink.Handle(screenHub))
	api := r.Group("/api")

	{
		//api.POST("/getAppRunCountByAscending", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetAppRunCountByAscending)
		api.POST("/applications/getEssentialApps", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetEssentialApps)
		api.POST("/backup/backupApps", middleware.Auth, handler.BackupApps)
		api.POST("/backup/listBackups", middleware.Auth, handler.ListBackups)
		api.POST("/backup/uploadBackup", middleware.Auth, handler.UploadBackup)
		api.POST("/backup/setProcessStatus", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.SetProcessStatus)

		api.GET("/getwebrtcconfig", handler.GetWebRTCConfig)
		// 该接口由客户端通过 post2serverraw 拉取（不做 AES 处理），因此不挂 AES 中间件。
		api.POST("/blacklist/listBlacklist", middleware.Auth, handler.ListBlacklist)

		api.GET("/updateAppVersion", handler.UpdateAppVersion)
		api.GET("/getAppVersion", handler.GetAppVersion)
		api.GET("/getdebugapk", handler.GetDebugApk)
		api.GET("/go_scripts/*file_name", handler.GetGoScripts)
		api.GET("/go_models/*file_name", handler.GetGoModels)
		api.GET("/ws", websocket.Handle(wsHub))

		api.POST("/deepseek", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.DeepSeek)

		api.GET("/scripts_tree", handler.GetScriptsTree)
		api.POST("/file/uploadFile", handler.UploadFile)
		api.GET("/scripts", middleware.Auth, handler.ListScripts)
		api.GET("/scripts/:id", middleware.Auth, handler.GetScript)
		api.POST("/scripts", middleware.Auth, handler.CreateScript)
		api.PATCH("/scripts/:id", middleware.Auth, handler.UpdateScript)
		api.PATCH("/scripts/:id/category", middleware.Auth, handler.UpdateScriptCategoryOnly)
		api.POST("/scripts/AddScriptToCategory", middleware.Auth, handler.AddScriptToCategory)
		api.DELETE("/scripts/:id", middleware.Auth, handler.DeleteScript)
		api.GET("/script_categories", middleware.Auth, handler.ListScriptCategories)

		api.POST("/script_categories", middleware.Auth, handler.CreateScriptCategory)
		api.PATCH("/script_categories/:id", middleware.Auth, handler.UpdateScriptCategory)
		api.DELETE("/script_categories/:id", middleware.Auth, handler.DeleteScriptCategory)
		api.POST("/user/login", handler.Login)
		api.POST("/user/loginWithSerial", handler.LoginWithSerial)
		api.POST("/user/register", handler.Register)
		api.POST("/devices/register", middleware.AesRequest, middleware.AesResponse, handler.RegisterDevice)
		api.POST("/devices/:serial/appendLog", handler.AppendLog)
		api.POST("/devices/getinitshellscripts", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetInitShellScripts)
		api.POST("/device/gettrickeystoreconfig", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetTrickStoreConfig)
		api.POST("/device/getwhitelistapps", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetWhitelistApps)
		api.POST("/device/getappcategorys", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetAppsCategory)
		api.GET("/devices/expireTime", middleware.Auth, handler.GetDeviceExpireTime)
		api.GET("/user/profileWithSerial", middleware.Auth, handler.GetUserProfileWithSerial)
		api.POST("/devices/save_profile_note", middleware.Auth, handler.SaveProfileNote)
		api.GET("/devices/get_profile_note", middleware.Auth, handler.GetProfileNote)
		api.POST("/devices/save_profile_serial", middleware.Auth, handler.SaveProfileSerial)
		api.GET("/devices/get_profile_serial", middleware.Auth, handler.GetProfileSerial)
		api.POST("/user/save_ip_group_limit", middleware.Auth, handler.SaveIpGroupLimit)
		api.GET("/user/get_ip_group_limit", middleware.Auth, handler.GetIpGroupLimit)
		api.POST("/user/save_sleep_after_task", middleware.Auth, handler.SaveSleepAfterTask)
		api.GET("/user/get_sleep_after_task", middleware.Auth, handler.GetSleepAfterTask)
		api.POST("/user/save_deepseek_key", middleware.Auth, handler.SaveDeepseekKey)
		api.GET("/user/get_deepseek_key", middleware.Auth, handler.GetDeepseekKey)
		api.POST("/user/save_net_cam_serial", middleware.Auth, handler.SaveNetCamSerial)
		api.GET("/user/get_net_cam_serial", middleware.Auth, handler.GetNetCamSerial)
		api.POST("/user/get_user_config", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetUserConfig)
		api.POST("/get_ip_lock", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetIPLock)
		api.POST("/devices/reset_device/:serial", middleware.Auth, handler.ResetDeviceBySerial)
		api.GET("/user/profile", middleware.Auth, handler.GetUserProfile)
		api.POST("/user", middleware.Auth, handler.CreateUser)
		api.POST("/user/activate", middleware.Auth, handler.ActivateUser)
		api.GET("/applications", middleware.Auth, handler.ListApplications)
		api.POST("/applications/installRandomApp", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.InstallRandomApp)
		api.POST("/tagdevice/getdevcietagkeywords", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetDeviceTagKeywords)
		api.POST("/applications", middleware.Auth, handler.SaveApplications)
		api.GET("/devices", middleware.Auth, handler.SearchDevices)
		api.POST("/devices/getDevicesTree", middleware.Auth, handler.GetDevicesTree)
		api.POST("/devices/groups", middleware.Auth, handler.CreateDeviceGroup)
		api.DELETE("/devices/groups/:id", middleware.Auth, handler.DeleteDeviceGroup)
		api.POST("/devices/sort_numbers", middleware.Auth, handler.UpdateDeviceSortNumbers)
		api.PATCH("/devices/meta/:id", middleware.Auth, handler.UpdateDeviceMeta)
		api.PATCH("/devices/svip/:id", middleware.Auth, handler.UpdateDeviceSvip)
		api.PATCH("/devices/add_device_expire_time/:id", middleware.Auth, handler.UpdateDevice)
		api.POST("/plan_tasks/list", middleware.Auth, handler.ListPlanTasks)
		api.POST("/plan_tasks/create", middleware.Auth, handler.CreatePlanTask)
		api.POST("/plan_tasks/update", middleware.Auth, handler.UpdatePlanTask)
		api.POST("/plan_tasks/delete", middleware.Auth, handler.DeletePlanTask)
		api.POST("/plan_tasks/setDevices", middleware.Auth, handler.SetPlanTaskDevices)
		api.POST("/plan_tasks/setItems", middleware.Auth, handler.SetPlanTaskItems)
		api.POST("/crontabtasks/listCrontabTasks", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.ListCrontabTasks)
		api.POST("/crontabtasks/list", middleware.Auth, handler.ListCrontabTasksAdmin)
		api.POST("/crontabtasks/create", middleware.Auth, handler.CreateCrontabTask)
		api.POST("/crontabtasks/update", middleware.Auth, handler.UpdateCrontabTask)
		api.POST("/crontabtasks/delete", middleware.Auth, handler.DeleteCrontabTask)
		api.POST("/task/getTaskDetail", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetTaskDetail)
		api.POST("/device/syncUsers", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.SyncUsers)
		api.POST("/task/clientAddTask", middleware.Auth, handler.ClientAddTask)
		api.POST("/task/clientAddSubTask", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.ClientAddSubTask)
		api.POST("/task/clientGetScriptIdByExecureHistory", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.ClientGetScriptIdByExecureHistory)
		api.POST("/questionapp/answer", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.AnswerQuestion)
		api.POST("/task/clientStopTask", middleware.Auth, handler.ClientStopTask)
		api.POST("/task/clientPauseTask", middleware.Auth, handler.ClientPauseTask)
		api.POST("/task/clientFinishTask", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.ClientFinishTask)
		api.POST("/getrandomcontacts", middleware.Auth, middleware.AesRequest, middleware.AesResponse, handler.GetRandomContacts)

		api.POST("/task/executionStats", middleware.Auth, handler.GetTaskExecutionStats)
		api.POST("/udp/cmdcallback", handler.CmdCallback)
		api.POST("/udp/shelloutput", handler.ShellOutput)
		// 设备凭 script_id 拉取脚本内容，无鉴权（script_id 不可猜测且 20s 过期）
		api.POST("/dev/getDevScriptContent/:id", handler.GetDevScriptContent)

		dev := api.Group("/dev", middleware.Auth)
		{
			dev.GET("/getDevices", handler.GetDevices)
			dev.GET("/getScreenShot", handler.GetScreenShot)
			dev.GET("/getXmlLayout", handler.GetXmlLayout)
			dev.POST("/runDevScript", handler.RunDevScript)
			dev.POST("/runShell", handler.RunShell)
			dev.POST("/shell", handler.RunShellSession)
			dev.GET("/shellStream", handler.ShellStream)
			dev.POST("/sendScreenLinkCmd", handler.SendScreenLinkCmd)
			dev.POST("/sendNetCamCmd", handler.SendNetCamCmd)
			dev.POST("/installApk", handler.InstallDroppedApk)
		}
		api.POST("/third/getQuNaTask", handler.GetQuNaTask)
		api.POST("/third/updateQuNaTaskResult", handler.UpdateQuNaTaskResult)
		api.POST("/third/uploadQuNaTask", middleware.Auth, handler.UploadQuNaTask)
		api.POST("/third/getQuNaTaskSummaryList", middleware.Auth, handler.GetQuNaTaskSummaryList)

	}
	redroid_server := api.Group("/redroid_server", middleware.Auth)
	{
		redroid_server.POST("/create", handler.CreateRedroidServer)
		redroid_server.POST("/update", handler.UpdateRedroidServer)
		redroid_server.POST("/delete", handler.DeleteRedroidServer)
		redroid_server.GET("/list", handler.ListRedroidServers)
		redroid_server.GET("/get", handler.GetRedroidServer)
		redroid_server.GET("/containers", handler.ListRedroidServerContainers)
		redroid_server.POST("/container/create", handler.CreateRedroidContainer)
		redroid_server.POST("/container/start", handler.StartRedroidContainer)
		redroid_server.POST("/container/stop", handler.StopRedroidContainer)
		redroid_server.POST("/container/delete", handler.DeleteRedroidContainer)
		redroid_server.GET("/container/location", handler.GetRedroidContainerLocation)
		redroid_server.POST("/container/postgetlocation", middleware.AesRequest, middleware.AesResponse, handler.GetRedroidContainerLocation)
		redroid_server.POST("/container/location", handler.UpdateRedroidContainerLocation)
	}
	r.Static("/images", config.Cfg.SOLUTION_DIR+"/antares_assets/images")
	r.Static("/files", config.Cfg.SOLUTION_DIR+"/antares_assets/files")
	go udpserver.Run(config.Cfg.Server.UDPPort)
	go screenlink.RunSTUN()

	addr := ":" + config.Cfg.Server.Port
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}

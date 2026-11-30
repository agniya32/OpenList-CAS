package handles

import (
	"math"
	"strings"
	"time"

	"github.com/OpenListTeam/OpenList/v4/internal/conf"
	"github.com/OpenListTeam/OpenList/v4/internal/model"
	"github.com/OpenListTeam/OpenList/v4/internal/task"

	"github.com/OpenListTeam/OpenList/v4/internal/fs"
	"github.com/OpenListTeam/OpenList/v4/internal/offline_download/tool"
	"github.com/OpenListTeam/OpenList/v4/pkg/utils"
	"github.com/OpenListTeam/OpenList/v4/server/common"
	"github.com/OpenListTeam/tache"
	"github.com/gin-gonic/gin"
)

type TaskInfo struct {
	ID          string      `json:"id"`
	Name        string      `json:"name"`
	Creator     string      `json:"creator"`
	CreatorRole int         `json:"creator_role"`
	State       tache.State `json:"state"`
	Status      string      `json:"status"`
	Progress    float64     `json:"progress"`
	StartTime   *time.Time  `json:"start_time"`
	EndTime     *time.Time  `json:"end_time"`
	TotalBytes  int64       `json:"total_bytes"`
	Error       string      `json:"error"`
	// Optional fields for transfer tasks (copy/move)
	DstName       string `json:"dst_name,omitempty"`
	SrcPath       string `json:"src_path,omitempty"`
	DstPath       string `json:"dst_path,omitempty"`
	SuggestedName string `json:"suggested_name,omitempty"` // pinyin suggestion when name error
}

func getTaskInfo[T task.TaskExtensionInfo](task T) TaskInfo {
	errMsg := ""
	if task.GetErr() != nil {
		errMsg = task.GetErr().Error()
	}
	progress := task.GetProgress()
	// if progress is NaN, set it to 100
	if math.IsNaN(progress) {
		progress = 100
	}
	creatorName := ""
	creatorRole := -1
	if task.GetCreator() != nil {
		creatorName = task.GetCreator().Username
		creatorRole = task.GetCreator().Role
	}
	info := TaskInfo{
		ID:          task.GetID(),
		Name:        task.GetName(),
		Creator:     creatorName,
		CreatorRole: creatorRole,
		State:       task.GetState(),
		Status:      task.GetStatus(),
		Progress:    progress,
		StartTime:   task.GetStartTime(),
		EndTime:     task.GetEndTime(),
		TotalBytes:  task.GetTotalBytes(),
		Error:       errMsg,
	}
	// Fill transfer-specific fields when available
	if ft, ok := any(task).(*fs.FileTransferTask); ok {
		info.DstName = ft.DstName
		info.SrcPath = ft.SrcActualPath
		info.DstPath = ft.DstActualPath
		// Suggest pinyin name when error looks like invalid filename
		if errMsg != "" && utils.IsLikelyInvalidNameError(task.GetErr()) {
			srcBase := ft.SrcActualPath
			if i := strings.LastIndex(srcBase, "/"); i >= 0 {
				srcBase = srcBase[i+1:]
			}
			if ft.DstName != "" {
				srcBase = ft.DstName
			}
			info.SuggestedName = utils.SanitizeFileNameWithPinyin(srcBase)
		}
	}
	return info
}

func getTaskInfos[T task.TaskExtensionInfo](tasks []T) []TaskInfo {
	return utils.MustSliceConvert(tasks, getTaskInfo[T])
}

func argsContains[T comparable](v T, slice ...T) bool {
	return utils.SliceContains(slice, v)
}

func getUserInfo(c *gin.Context) (bool, uint, bool) {
	if user, ok := c.Request.Context().Value(conf.UserKey).(*model.User); ok {
		return user.IsAdmin(), user.ID, true
	} else {
		return false, 0, false
	}
}

func getTargetedHandler[T task.TaskExtensionInfo](manager task.Manager[T], callback func(c *gin.Context, task T)) gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			// if there is no bug, here is unreachable
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		t, ok := manager.GetByID(c.Query("tid"))
		if !ok {
			common.ErrorStrResp(c, "task not found", 404)
			return
		}
		if !isAdmin && uid != t.GetCreator().ID {
			// to avoid an attacker using error messages to guess valid TID, return a 404 rather than a 403
			common.ErrorStrResp(c, "task not found", 404)
			return
		}
		callback(c, t)
	}
}

func getBatchHandler[T task.TaskExtensionInfo](manager task.Manager[T], callback func(task T)) gin.HandlerFunc {
	return func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		var tids []string
		if err := c.ShouldBind(&tids); err != nil {
			common.ErrorStrResp(c, "invalid request format", 400)
			return
		}
		retErrs := make(map[string]string)
		for _, tid := range tids {
			t, ok := manager.GetByID(tid)
			if !ok || (!isAdmin && uid != t.GetCreator().ID) {
				retErrs[tid] = "task not found"
				continue
			}
			callback(t)
		}
		common.SuccessResp(c, retErrs)
	}
}

func taskRoute[T task.TaskExtensionInfo](g *gin.RouterGroup, manager task.Manager[T], allowRetry ...bool) {
	canRetry := len(allowRetry) == 0 || allowRetry[0]
	g.GET("/undone", func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			// if there is no bug, here is unreachable
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		common.SuccessResp(c, getTaskInfos(manager.GetByCondition(func(task T) bool {
			// avoid directly passing the user object into the function to reduce closure size
			return (isAdmin || uid == task.GetCreator().ID) &&
				argsContains(task.GetState(), tache.StatePending, tache.StateRunning, tache.StateCanceling,
					tache.StateErrored, tache.StateFailing, tache.StateWaitingRetry, tache.StateBeforeRetry)
		})))
	})
	g.GET("/done", func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			// if there is no bug, here is unreachable
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		common.SuccessResp(c, getTaskInfos(manager.GetByCondition(func(task T) bool {
			return (isAdmin || uid == task.GetCreator().ID) &&
				argsContains(task.GetState(), tache.StateCanceled, tache.StateFailed, tache.StateSucceeded)
		})))
	})
	g.POST("/info", getTargetedHandler(manager, func(c *gin.Context, task T) {
		common.SuccessResp(c, getTaskInfo(task))
	}))
	g.POST("/cancel", getTargetedHandler(manager, func(c *gin.Context, task T) {
		manager.Cancel(task.GetID())
		common.SuccessResp(c)
	}))
	g.POST("/delete", getTargetedHandler(manager, func(c *gin.Context, task T) {
		manager.Remove(task.GetID())
		common.SuccessResp(c)
	}))
	if canRetry {
		g.POST("/retry", getTargetedHandler(manager, func(c *gin.Context, task T) {
			manager.Retry(task.GetID())
			common.SuccessResp(c)
		}))
	}
	g.POST("/cancel_some", getBatchHandler(manager, func(task T) {
		manager.Cancel(task.GetID())
	}))
	g.POST("/delete_some", getBatchHandler(manager, func(task T) {
		manager.Remove(task.GetID())
	}))
	if canRetry {
		g.POST("/retry_some", getBatchHandler(manager, func(task T) {
			manager.Retry(task.GetID())
		}))
	}
	g.POST("/clear_done", func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			// if there is no bug, here is unreachable
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		manager.RemoveByCondition(func(task T) bool {
			return (isAdmin || uid == task.GetCreator().ID) &&
				argsContains(task.GetState(), tache.StateCanceled, tache.StateFailed, tache.StateSucceeded)
		})
		common.SuccessResp(c)
	})
	g.POST("/clear_succeeded", func(c *gin.Context) {
		isAdmin, uid, ok := getUserInfo(c)
		if !ok {
			// if there is no bug, here is unreachable
			common.ErrorStrResp(c, "user invalid", 401)
			return
		}
		manager.RemoveByCondition(func(task T) bool {
			return (isAdmin || uid == task.GetCreator().ID) && task.GetState() == tache.StateSucceeded
		})
		common.SuccessResp(c)
	})
	if canRetry {
		g.POST("/retry_failed", func(c *gin.Context) {
			isAdmin, uid, ok := getUserInfo(c)
			if !ok {
				common.ErrorStrResp(c, "user invalid", 401)
				return
			}
			tasks := manager.GetByCondition(func(task T) bool {
				return (isAdmin || uid == task.GetCreator().ID) && task.GetState() == tache.StateFailed
			})
			for _, t := range tasks {
				manager.Retry(t.GetID())
			}
			common.SuccessResp(c)
		})
	}

	// Rename destination name for a failed/canceled transfer task, then user can retry
	g.POST("/rename", getTargetedHandler(manager, func(c *gin.Context, t T) {
		var req struct {
			DstName string `json:"dst_name"`
		}
		if err := c.ShouldBind(&req); err != nil {
			common.ErrorStrResp(c, "invalid request format", 400)
			return
		}
		req.DstName = strings.TrimSpace(req.DstName)
		if req.DstName == "" {
			common.ErrorStrResp(c, "dst_name is required", 400)
			return
		}
		st := t.GetState()
		if st != tache.StateFailed && st != tache.StateCanceled && st != tache.StateSucceeded {
			common.ErrorStrResp(c, "only failed/canceled/succeeded tasks can be renamed", 400)
			return
		}
		ft, ok := any(t).(*fs.FileTransferTask)
		if !ok {
			common.ErrorStrResp(c, "rename is only supported for copy/move tasks", 400)
			return
		}
		ft.DstName = utils.SanitizeFileName(req.DstName)
		if persister, ok := any(t).(interface{ Persist() }); ok {
			persister.Persist()
		}
		common.SuccessResp(c, getTaskInfo(t))
	}))
}


func SetupTaskRoute(g *gin.RouterGroup) {
	taskRoute(g.Group("/upload"), fs.UploadTaskManager)
	taskRoute(g.Group("/copy"), fs.CopyTaskManager)
	taskRoute(g.Group("/move"), fs.MoveTaskManager)
	taskRoute(g.Group("/offline_download"), tool.DownloadTaskManager)
	taskRoute(g.Group("/offline_download_transfer"), tool.TransferTaskManager)
	taskRoute(g.Group("/decompress"), fs.ArchiveDownloadTaskManager)
	taskRoute(g.Group("/decompress_upload"), fs.ArchiveContentUploadTaskManager)
	taskRoute(g.Group("/compress"), fs.CompressUploadTaskManager)
	// 种子相关任务：之前生成哈希的任务既没有进度也没有出现在任务列表里，
	// 秒传/中转保存则是纯同步请求。现在两者都能在任务列表看到进度。
	taskRoute(g.Group("/seed_generate"), fs.SeedGenerateTaskManager)
	taskRoute(g.Group("/seed_save"), fs.SeedSaveTaskManager, false)
}

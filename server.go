package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	log "github.com/sirupsen/logrus"
)

// webTaskManager Web 模式下的全局任务管理器
var webTaskManager = NewTaskManager()

// enableCORS 设置 CORS 响应头
func enableCORS(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}

// handleDownload 处理下载请求 POST /api/download
func handleDownload(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req DownloadRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.URL == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}
	if len(req.Bounds) != 4 {
		http.Error(w, "Invalid bounds: expected [west, south, east, north]", http.StatusBadRequest)
		return
	}

	setRequestDefaults(&req)

	taskID := newTaskID()
	dt := &DownloadTask{
		ID:        taskID,
		Status:    "pending",
		Progress:  0,
		Message:   "Task created",
		StartTime: time.Now(),
	}
	webTaskManager.AddTask(taskID, dt)

	go runDownload(webTaskManager, taskID, req, nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"taskId": taskID,
		"status": "pending",
	})
}

// handleTaskStatus 获取任务状态 GET /api/task/status?id=<taskID>
func handleTaskStatus(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	taskID := r.URL.Query().Get("id")
	if taskID == "" {
		http.Error(w, "Task ID is required", http.StatusBadRequest)
		return
	}

	task, ok := webTaskManager.GetTask(taskID)
	if !ok {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// handleTaskList 获取所有任务 GET /api/task/list
func handleTaskList(w http.ResponseWriter, r *http.Request) {
	enableCORS(w)
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusOK)
		return
	}

	tasks := webTaskManager.GetAllTasks()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(tasks)
}

// StartServer 启动 Web UI HTTP 服务器
func StartServer(port int) {
	http.Handle("/", http.FileServer(http.Dir("./web")))
	http.HandleFunc("/api/download", handleDownload)
	http.HandleFunc("/api/task/status", handleTaskStatus)
	http.HandleFunc("/api/task/list", handleTaskList)

	addr := fmt.Sprintf(":%d", port)
	log.Infof("Web server running at http://localhost%s", addr)

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}

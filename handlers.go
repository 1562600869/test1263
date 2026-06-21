package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type response struct {
	Code    int         `json:"code"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, response{Code: status, Message: msg})
}

func writeSuccess(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, response{Code: 0, Message: "success", Data: data})
}

func parseID(path string, prefix string) (int64, error) {
	rest := strings.TrimPrefix(path, prefix)
	idStr := strings.TrimPrefix(rest, "/")
	return strconv.ParseInt(idStr, 10, 64)
}

func handleMaterials(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ms, err := ListMaterials()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeSuccess(w, ms)
	case http.MethodPost:
		var m Material
		if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
			writeError(w, http.StatusBadRequest, "请求体解析失败: "+err.Error())
			return
		}
		if err := CreateMaterial(&m); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeSuccess(w, m)
	default:
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

func handleProjects(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		ps, err := ListProjects()
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		writeSuccess(w, ps)
	case http.MethodPost:
		var p Project
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			writeError(w, http.StatusBadRequest, "请求体解析失败: "+err.Error())
			return
		}
		if err := CreateProject(&p); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		writeSuccess(w, p)
	default:
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
	}
}

type statusReq struct {
	Status string `json:"status"`
}

func handleProjectStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	id, err := parseID(r.URL.Path, "/api/projects")
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的项目ID")
		return
	}
	var req statusReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体解析失败: "+err.Error())
		return
	}
	if err := UpdateProjectStatus(id, req.Status); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSuccess(w, nil)
}

type usageReq struct {
	ProjectID  int64 `json:"project_id"`
	MaterialID int64 `json:"material_id"`
	Quantity   int   `json:"quantity"`
}

func handleUseMaterial(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	var req usageReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "请求体解析失败: "+err.Error())
		return
	}
	if err := UseMaterial(req.ProjectID, req.MaterialID, req.Quantity); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeSuccess(w, nil)
}

func handleProjectUsages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	id, err := parseID(r.URL.Path, "/api/projects")
	if err != nil {
		writeError(w, http.StatusBadRequest, "无效的项目ID")
		return
	}
	pc, err := GetProjectUsages(id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if pc == nil {
		writeError(w, http.StatusNotFound, "项目不存在")
		return
	}
	writeSuccess(w, pc)
}

func handleStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	stats, err := GetMonthlyTypeStats()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeSuccess(w, stats)
}

func handleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "方法不允许")
		return
	}
	writeSuccess(w, map[string]interface{}{
		"material_types": MaterialTypes,
		"project_types":  ProjectTypes,
		"project_statuses": ProjectStatuses,
	})
}

func RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/materials", handleMaterials)
	mux.HandleFunc("/api/projects", handleProjects)
	mux.HandleFunc("/api/projects/", func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		if strings.HasSuffix(path, "/status") {
			r.URL.Path = strings.TrimSuffix(path, "/status")
			handleProjectStatus(w, r)
		} else if strings.HasSuffix(path, "/usages") {
			r.URL.Path = strings.TrimSuffix(path, "/usages")
			handleProjectUsages(w, r)
		} else {
			writeError(w, http.StatusNotFound, "路由不存在")
		}
	})
	mux.HandleFunc("/api/usages", handleUseMaterial)
	mux.HandleFunc("/api/stats/monthly", handleStats)
	mux.HandleFunc("/api/config", handleConfig)
}

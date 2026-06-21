package main

import (
	"database/sql"
	"errors"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type Material struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	Type     string `json:"type"`
	Quantity int    `json:"quantity"`
	Unit     string `json:"unit"`
	Price    int    `json:"price"`
}

type Project struct {
	ID         int64   `json:"id"`
	Name       string  `json:"name"`
	Type       string  `json:"type"`
	Client     string  `json:"client"`
	Area       int     `json:"area"`
	Status     string  `json:"status"`
	CreatedAt  string  `json:"created_at"`
	FinishedAt *string `json:"finished_at"`
}

type Usage struct {
	ID         int64  `json:"id"`
	ProjectID  int64  `json:"project_id"`
	MaterialID int64  `json:"material_id"`
	Quantity   int    `json:"quantity"`
	UsedAt     string `json:"used_at"`
	Material   *Material `json:"material,omitempty"`
}

type UsageDetail struct {
	Usage
	ProjectName  string `json:"project_name"`
	MaterialName string `json:"material_name"`
	Unit         string `json:"unit"`
	UnitPrice    int    `json:"unit_price"`
	TotalCost    int    `json:"total_cost"`
}

type ProjectCost struct {
	ProjectID   int64  `json:"project_id"`
	ProjectName string `json:"project_name"`
	TotalCost   int    `json:"total_cost"`
	Usages      []UsageDetail `json:"usages"`
}

type TypeStats struct {
	Type         string `json:"type"`
	ProjectCount int    `json:"project_count"`
	TotalArea    int    `json:"total_area"`
}

var MaterialTypes = []string{"颜料", "画笔", "底料", "溶剂", "其他"}
var ProjectTypes = []string{"室内壁画", "室外壁画", "油画", "插画", "其他"}
var ProjectStatuses = []string{"洽谈中", "进行中", "已完成", "已取消"}

var db *sql.DB

func InitDB(dbPath string) error {
	var err error
	db, err = sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}

	db.SetMaxOpenConns(1)

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS materials (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('颜料','画笔','底料','溶剂','其他')),
			quantity INTEGER NOT NULL CHECK(quantity > 0),
			unit TEXT NOT NULL,
			price INTEGER NOT NULL CHECK(price >= 0)
		);

		CREATE TABLE IF NOT EXISTS projects (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			type TEXT NOT NULL CHECK(type IN ('室内壁画','室外壁画','油画','插画','其他')),
			client TEXT NOT NULL,
			area INTEGER NOT NULL CHECK(area > 0),
			status TEXT NOT NULL DEFAULT '洽谈中' CHECK(status IN ('洽谈中','进行中','已完成','已取消')),
			created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			finished_at DATETIME
		);

		CREATE TABLE IF NOT EXISTS usages (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			project_id INTEGER NOT NULL,
			material_id INTEGER NOT NULL,
			quantity INTEGER NOT NULL CHECK(quantity > 0),
			used_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (project_id) REFERENCES projects(id),
			FOREIGN KEY (material_id) REFERENCES materials(id)
		);

		CREATE INDEX IF NOT EXISTS idx_usages_project ON usages(project_id);
		CREATE INDEX IF NOT EXISTS idx_usages_material ON usages(material_id);
	`)
	return err
}

func CloseDB() {
	if db != nil {
		db.Close()
	}
}

func isValidMaterialType(t string) bool {
	for _, v := range MaterialTypes {
		if v == t {
			return true
		}
	}
	return false
}

func isValidProjectType(t string) bool {
	for _, v := range ProjectTypes {
		if v == t {
			return true
		}
	}
	return false
}

func isValidProjectStatus(s string) bool {
	for _, v := range ProjectStatuses {
		if v == s {
			return true
		}
	}
	return false
}

var statusOrder = []string{"洽谈中", "进行中", "已完成"}

func statusTransitionAllowed(current, next string) bool {
	if current == "已取消" || next == "已取消" {
		return false
	}
	if current == next {
		return false
	}
	var currentIdx, nextIdx int
	foundCur, foundNext := false, false
	for i, s := range statusOrder {
		if s == current {
			currentIdx = i
			foundCur = true
		}
		if s == next {
			nextIdx = i
			foundNext = true
		}
	}
	if !foundCur || !foundNext {
		return false
	}
	return nextIdx == currentIdx+1
}

func CreateMaterial(m *Material) error {
	if !isValidMaterialType(m.Type) {
		return errors.New("无效的材料类型")
	}
	if m.Quantity <= 0 {
		return errors.New("库存数量必须是正整数")
	}
	if m.Price < 0 {
		return errors.New("单价不能为负")
	}
	if m.Name == "" || m.Unit == "" {
		return errors.New("材料名和单位不能为空")
	}
	res, err := db.Exec(
		"INSERT INTO materials(name, type, quantity, unit, price) VALUES(?, ?, ?, ?, ?)",
		m.Name, m.Type, m.Quantity, m.Unit, m.Price,
	)
	if err != nil {
		return err
	}
	m.ID, err = res.LastInsertId()
	return err
}

func ListMaterials() ([]Material, error) {
	rows, err := db.Query("SELECT id, name, type, quantity, unit, price FROM materials ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ms := make([]Material, 0)
	for rows.Next() {
		var m Material
		err := rows.Scan(&m.ID, &m.Name, &m.Type, &m.Quantity, &m.Unit, &m.Price)
		if err != nil {
			return nil, err
		}
		ms = append(ms, m)
	}
	return ms, rows.Err()
}

func GetMaterial(id int64) (*Material, error) {
	var m Material
	err := db.QueryRow("SELECT id, name, type, quantity, unit, price FROM materials WHERE id = ?", id).
		Scan(&m.ID, &m.Name, &m.Type, &m.Quantity, &m.Unit, &m.Price)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func CreateProject(p *Project) error {
	if !isValidProjectType(p.Type) {
		return errors.New("无效的项目类型")
	}
	if p.Area <= 0 {
		return errors.New("面积必须是正整数")
	}
	if p.Name == "" || p.Client == "" {
		return errors.New("项目名和委托方不能为空")
	}
	if p.Status == "" {
		p.Status = "洽谈中"
	}
	if !isValidProjectStatus(p.Status) {
		return errors.New("无效的项目状态")
	}
	res, err := db.Exec(
		"INSERT INTO projects(name, type, client, area, status) VALUES(?, ?, ?, ?, ?)",
		p.Name, p.Type, p.Client, p.Area, p.Status,
	)
	if err != nil {
		return err
	}
	p.ID, err = res.LastInsertId()
	return err
}

func ListProjects() ([]Project, error) {
	rows, err := db.Query("SELECT id, name, type, client, area, status, created_at, finished_at FROM projects ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	ps := make([]Project, 0)
	for rows.Next() {
		var p Project
		err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Client, &p.Area, &p.Status, &p.CreatedAt, &p.FinishedAt)
		if err != nil {
			return nil, err
		}
		ps = append(ps, p)
	}
	return ps, rows.Err()
}

func GetProject(id int64) (*Project, error) {
	var p Project
	err := db.QueryRow("SELECT id, name, type, client, area, status, created_at, finished_at FROM projects WHERE id = ?", id).
		Scan(&p.ID, &p.Name, &p.Type, &p.Client, &p.Area, &p.Status, &p.CreatedAt, &p.FinishedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func UpdateProjectStatus(id int64, nextStatus string) error {
	if !isValidProjectStatus(nextStatus) {
		return errors.New("无效的项目状态")
	}
	p, err := GetProject(id)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("项目不存在")
	}
	if !statusTransitionAllowed(p.Status, nextStatus) {
		return errors.New("状态转换不允许")
	}
	var finishedAt interface{}
	if nextStatus == "已完成" || nextStatus == "已取消" {
		finishedAt = time.Now().Format("2006-01-02 15:04:05")
	} else {
		finishedAt = nil
	}
	_, err = db.Exec("UPDATE projects SET status = ?, finished_at = ? WHERE id = ?", nextStatus, finishedAt, id)
	return err
}

func UseMaterial(projectID, materialID int64, quantity int) error {
	if quantity <= 0 {
		return errors.New("领用数量必须是正整数")
	}
	p, err := GetProject(projectID)
	if err != nil {
		return err
	}
	if p == nil {
		return errors.New("项目不存在")
	}
	if p.Status != "进行中" {
		return errors.New("只有进行中状态的项目才能领用材料")
	}
	m, err := GetMaterial(materialID)
	if err != nil {
		return err
	}
	if m == nil {
		return errors.New("材料不存在")
	}

	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	res, err := tx.Exec("UPDATE materials SET quantity = quantity - ? WHERE id = ? AND quantity >= ?", quantity, materialID, quantity)
	if err != nil {
		return err
	}
	affected, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if affected == 0 {
		var curQty int
		err = tx.QueryRow("SELECT quantity FROM materials WHERE id = ?", materialID).Scan(&curQty)
		if err != nil {
			return errors.New("库存扣减失败")
		}
		return errors.New("库存不足，差额：" + itoa(quantity-curQty) + " " + m.Unit)
	}

	_, err = tx.Exec("INSERT INTO usages(project_id, material_id, quantity) VALUES(?, ?, ?)", projectID, materialID, quantity)
	if err != nil {
		return err
	}

	return tx.Commit()
}

func itoa(i int) string {
	if i == 0 {
		return "0"
	}
	neg := false
	if i < 0 {
		neg = true
		i = -i
	}
	var buf [20]byte
	pos := len(buf)
	for i > 0 {
		pos--
		buf[pos] = byte('0' + i%10)
		i /= 10
	}
	if neg {
		pos--
		buf[pos] = '-'
	}
	return string(buf[pos:])
}

func GetProjectUsages(projectID int64) (*ProjectCost, error) {
	p, err := GetProject(projectID)
	if err != nil {
		return nil, err
	}
	if p == nil {
		return nil, nil
	}
	rows, err := db.Query(`
		SELECT u.id, u.project_id, u.material_id, u.quantity, u.used_at,
		       m.name, m.unit, m.price
		FROM usages u
		JOIN materials m ON u.material_id = m.id
		WHERE u.project_id = ?
		ORDER BY u.id DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pc := &ProjectCost{
		ProjectID:   p.ID,
		ProjectName: p.Name,
		Usages:      make([]UsageDetail, 0),
	}
	for rows.Next() {
		var ud UsageDetail
		err := rows.Scan(&ud.ID, &ud.ProjectID, &ud.MaterialID, &ud.Quantity, &ud.UsedAt,
			&ud.MaterialName, &ud.Unit, &ud.UnitPrice)
		if err != nil {
			return nil, err
		}
		ud.TotalCost = ud.UnitPrice * ud.Quantity
		pc.TotalCost += ud.TotalCost
		pc.Usages = append(pc.Usages, ud)
	}
	return pc, rows.Err()
}

func GetMonthlyTypeStats() ([]TypeStats, error) {
	now := time.Now()
	year, month, _ := now.Date()
	start := time.Date(year, month, 1, 0, 0, 0, 0, now.Location())
	rows, err := db.Query(`
		SELECT type, COUNT(*), COALESCE(SUM(area), 0)
		FROM projects
		WHERE created_at >= ?
		GROUP BY type
		ORDER BY type
	`, start.Format("2006-01-02 15:04:05"))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	stats := make([]TypeStats, 0)
	for rows.Next() {
		var s TypeStats
		err := rows.Scan(&s.Type, &s.ProjectCount, &s.TotalArea)
		if err != nil {
			return nil, err
		}
		stats = append(stats, s)
	}
	return stats, rows.Err()
}

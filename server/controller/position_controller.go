package controller

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"starter/model"
	"starter/service"
)

func registerPositions(api *gin.RouterGroup, handle func(string, endpoint) gin.HandlerFunc) {
	api.GET("/positions", handle(model.PositionList, positions))
	api.POST("/positions", handle(model.PositionManage, savePosition))
	api.PUT("/positions/:id", handle(model.PositionManage, savePosition))
	api.DELETE("/positions/:id", handle(model.PositionManage, deletePosition))
	api.GET("/positions/:id/members", handle(model.PositionMembers, positionMembers))
	api.GET("/users/:id/positions", handle(model.AssignPosition, userPositions))
	api.PUT("/users/:id/positions", handle(model.AssignPosition, assignPositions))
}

func positionBody(c *gin.Context, body any) bool {
	d := json.NewDecoder(http.MaxBytesReader(c.Writer, c.Request.Body, 16384))
	d.DisallowUnknownFields()
	return d.Decode(body) == nil && d.Decode(new(any)) == io.EOF
}

func positionID(c *gin.Context) uint64 {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		return 0
	}
	return id
}

func positions(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Positions(c.Request.Context(), q)
}

func positionMembers(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	id := positionID(c)
	if id == 0 {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.PositionMembers(c.Request.Context(), id, q)
}

func savePosition(c *gin.Context, s service.SystemService) (any, error) {
	var body struct {
		Code      string `json:"code"`
		Name      string `json:"name"`
		SortOrder int    `json:"sortOrder"`
		Version   uint32 `json:"version"`
	}
	if !positionBody(c, &body) {
		return nil, inputError("请提交单个有效的岗位 JSON 对象，检查字段及类型")
	}
	p := model.Position{Code: body.Code, Name: body.Name, SortOrder: body.SortOrder, Version: body.Version}
	if !p.Normalize() {
		return nil, inputError("请检查岗位编码、名称和排序值")
	}
	if c.Request.Method == http.MethodPut {
		p.ID = positionID(c)
		if p.ID == 0 || p.Version == 0 {
			return nil, inputError("岗位编号和版本号必须是正整数")
		}
	} else if p.Version != 0 {
		return nil, inputError("新增岗位时版本号必须为零")
	}
	return s.SavePosition(c.Request.Context(), p)
}

func deletePosition(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	version, err := strconv.ParseUint(c.Query("version"), 10, 32)
	if id == 0 || err != nil || version == 0 {
		return nil, inputError("岗位编号和版本号必须是正整数")
	}
	return nil, s.DeletePosition(c.Request.Context(), id, uint32(version))
}

func userPositions(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	if id == 0 {
		return nil, inputError("用户编号必须是正整数")
	}
	return s.UserPositions(c.Request.Context(), id)
}

func assignPositions(c *gin.Context, s service.SystemService) (any, error) {
	id := positionID(c)
	var body struct {
		PositionIDs []string `json:"positionIds"`
		Version     uint32   `json:"version"`
	}
	if id == 0 || !positionBody(c, &body) || body.PositionIDs == nil || len(body.PositionIDs) > 100 || body.Version == 0 {
		return nil, inputError("请检查用户编号、版本号和岗位编号列表，最多选择100个岗位")
	}
	values, err := ids(body.PositionIDs)
	if err != nil {
		return nil, err
	}
	seen := make(map[uint64]bool, len(values))
	for _, v := range values {
		if seen[v] {
			return nil, inputError("岗位编号不能重复")
		}
		seen[v] = true
	}
	return s.AssignPositions(c.Request.Context(), id, body.Version, values)
}

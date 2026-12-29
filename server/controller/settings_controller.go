package controller

import (
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"starter/model"
	"starter/service"
)

func registerSettings(api *gin.RouterGroup, handle func(string, endpoint) gin.HandlerFunc) {
	api.GET("/dictionaries", handle(model.DictionaryList, listDictionaries))
	api.POST("/dictionaries", handle(model.DictionaryManage, saveDictionary))
	api.PUT("/dictionaries/:id", handle(model.DictionaryManage, saveDictionary))
	api.DELETE("/dictionaries/:id", handle(model.DictionaryManage, deleteSetting))
	api.GET("/dictionaries/:id/items", handle(model.DictionaryList, listDictionaryItems))
	api.POST("/dictionaries/:id/items", handle(model.DictionaryManage, saveDictionaryItem))
	api.PUT("/dictionaries/:id/items/:itemId", handle(model.DictionaryManage, saveDictionaryItem))
	api.DELETE("/dictionaries/:id/items/:itemId", handle(model.DictionaryManage, deleteSetting))
	api.GET("/dictionary-options/:code", handle("", func(c *gin.Context, s service.SystemService) (any, error) {
		code := c.Param("code")
		if !model.ValidSettingCode(code) {
			return nil, inputError("字典编码格式不正确")
		}
		return s.DictionaryOptions(c.Request.Context(), code)
	}))
	api.GET("/parameters", handle(model.ParameterList, listParameters))
	api.GET("/parameters/:key", handle(model.ParameterList, func(c *gin.Context, s service.SystemService) (any, error) {
		key := c.Param("key")
		if !model.ValidParameterKey(key) {
			return nil, inputError("参数键格式不正确")
		}
		return s.Parameter(c.Request.Context(), key)
	}))
	api.POST("/parameters", handle(model.ParameterManage, saveParameter))
	api.PUT("/parameters/:id", handle(model.ParameterManage, saveParameter))
	api.DELETE("/parameters/:id", handle(model.ParameterManage, deleteParameter))
}
func listDictionaries(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Dictionaries(c.Request.Context(), q)
}
func listDictionaryItems(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || id == 0 {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.DictionaryItems(c.Request.Context(), id, q)
}
func listParameters(c *gin.Context, s service.SystemService) (any, error) {
	var q model.Query
	if err := bindQuery(c, &q); err != nil {
		return nil, err
	}
	return s.Parameters(c.Request.Context(), q)
}
func settingID(c *gin.Context, param string, v uint32) (uint64, error) {
	if c.Request.Method == "POST" && v == 0 {
		return 0, nil
	}
	id, err := strconv.ParseUint(c.Param(param), 10, 64)
	if err != nil || id == 0 || v == 0 || c.Request.Method == "POST" {
		return 0, inputError("请检查编号和版本号，新增时版本为零，修改或删除时须为正整数")
	}
	return id, nil
}

type DictionaryFields struct {
	Enabled   *bool  `json:"enabled" binding:"required"`
	SortOrder int    `json:"sortOrder" binding:"min=0,max=9999"`
	Version   uint32 `json:"version"`
}

func saveDictionary(c *gin.Context, s service.SystemService) (any, error) {
	var b struct {
		DictionaryFields
		Code string `json:"code"`
		Name string `json:"name" binding:"max=64"`
	}
	if err := bindJSON(c, &b); err != nil {
		return nil, err
	}
	if !model.ValidSettingCode(b.Code) || strings.TrimSpace(b.Name) == "" {
		return nil, inputError("请检查字典编码并填写名称")
	}
	id, err := settingID(c, "id", b.Version)
	if err != nil {
		return nil, err
	}
	return s.SaveDictionary(c.Request.Context(), model.Dictionary{ID: id, Code: b.Code, Name: strings.TrimSpace(b.Name), SortOrder: b.SortOrder, Enabled: *b.Enabled, Version: b.Version})
}
func saveDictionaryItem(c *gin.Context, s service.SystemService) (any, error) {
	var b struct {
		DictionaryFields
		Label string `json:"label" binding:"max=64"`
		Value string `json:"value" binding:"max=128"`
	}
	parent, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil || parent == 0 {
		return nil, inputError("编号必须是正整数")
	}
	if err := bindJSON(c, &b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(b.Label) == "" || strings.TrimSpace(b.Value) == "" {
		return nil, inputError("字典项标签和值不能为空")
	}
	id, err := settingID(c, "itemId", b.Version)
	if err != nil {
		return nil, err
	}
	return s.SaveDictionaryItem(c.Request.Context(), model.DictionaryItem{ID: id, DictionaryID: parent, DictionaryOption: model.DictionaryOption{Label: strings.TrimSpace(b.Label), Value: strings.TrimSpace(b.Value)}, SortOrder: b.SortOrder, Enabled: *b.Enabled, Version: b.Version})
}
func saveParameter(c *gin.Context, s service.SystemService) (any, error) {
	var b struct {
		Key     string `json:"key"`
		Name    string `json:"name" binding:"max=64"`
		Type    string `json:"type"`
		Value   string `json:"value"`
		Version uint32 `json:"version"`
	}
	if err := bindJSON(c, &b); err != nil {
		return nil, err
	}
	if strings.TrimSpace(b.Name) == "" || !model.ValidParameterKey(b.Key) {
		return nil, inputError("请填写名称并检查参数键")
	}
	id, err := settingID(c, "id", b.Version)
	if err != nil {
		return nil, err
	}
	p := model.Parameter{ID: id, Key: b.Key, Name: strings.TrimSpace(b.Name), Type: b.Type, Value: b.Value, Version: b.Version}
	if !p.ValidValue() {
		return nil, inputError("参数值与类型不匹配")
	}
	return s.SaveParameter(c.Request.Context(), p)
}
func deletion(c *gin.Context) (uint64, uint32, error) {
	v, err := strconv.ParseUint(c.Query("version"), 10, 32)
	if err != nil {
		return 0, 0, inputError("版本号必须是正整数")
	}
	id, err := settingID(c, "id", uint32(v))
	return id, uint32(v), err
}
func deleteSetting(c *gin.Context, s service.SystemService) (any, error) {
	id, v, err := deletion(c)
	if err != nil {
		return nil, err
	}
	if c.Param("itemId") == "" {
		return nil, s.DeleteDictionary(c.Request.Context(), id, v)
	}
	item, err := settingID(c, "itemId", v)
	if err != nil {
		return nil, err
	}
	return nil, s.DeleteDictionaryItem(c.Request.Context(), id, item, v)
}
func deleteParameter(c *gin.Context, s service.SystemService) (any, error) {
	id, v, err := deletion(c)
	if err != nil {
		return nil, err
	}
	return nil, s.DeleteParameter(c.Request.Context(), id, v)
}

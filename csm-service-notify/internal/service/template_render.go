package service

import (
	"bytes"
	"html/template"
	"sync"
)

// EmailRenderer 处理邮件模板缓存和渲染
type EmailRenderer struct {
	templates sync.Map // 缓存预编译的模板对象
}

// NewEmailRenderer 创建渲染器单例
func NewEmailRenderer() *EmailRenderer {
	return &EmailRenderer{}
}

// Render 渲染 HTML 内容
// tplID: 模板唯一标识（如数据库 ID 或 Name）
// tplContent: 模板字符串内容
// data: 注入模板的变量 (struct 或 map[string]interface{})
func (r *EmailRenderer) Render(tplID string, tplContent string, data map[string]string) (string, error) {
	var tpl *template.Template
	var err error

	// 1. 尝试从缓存获取预编译模板
	if cached, ok := r.templates.Load(tplID); ok {
		tpl = cached.(*template.Template)
	} else {
		// 2. 缓存未命中，进行编译并存入缓存
		tpl, err = template.New(tplID).Parse(tplContent)
		if err != nil {
			return "", err
		}
		r.templates.Store(tplID, tpl)
	}

	// 3. 执行渲染
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}

	return buf.String(), nil
}

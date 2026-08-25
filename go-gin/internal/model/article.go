package model

import "time"

// Article 文章实体，对应存储层的一条记录。
type Article struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	CreatedAt time.Time `json:"created_at"`
}

// PageResult 分页列表的统一返回结构。
type PageResult struct {
	Items    []Article `json:"items"`
	Total    int64     `json:"total"`
	Page     int       `json:"page"`
	PageSize int       `json:"page_size"`
}

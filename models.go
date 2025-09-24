package main

import "time"

type URLMapping struct {
    ID        int64     `json:"id"`
    ShortCode string    `json:"short_code"`
    LongURL   string    `json:"long_url"`
    Clicks    int64     `json:"click_count"`
    CreatedAt time.Time `json:"created_at"`
}

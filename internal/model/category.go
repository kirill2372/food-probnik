package model

import "time"

type Category struct {
    ID           int64     `json:"id"`
    RestaurantID int64     `json:"restaurant_id"`
    Name         string    `json:"name"`
    Description  *string   `json:"description,omitempty"`
    CreatedAt    time.Time `json:"created_at"`
    UpdatedAt    time.Time `json:"updated_at"`
}
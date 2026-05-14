package model

import "time"

type Platform string

const (
	PlatformBilibili     Platform = "bilibili"
	PlatformWeibo        Platform = "weibo"
	PlatformXiaohongshu  Platform = "xiaohongshu"
	PlatformWechat       Platform = "wechat"
	PlatformDouyin       Platform = "douyin"
)

type Up主 struct {
	ID        string
	Name      string
	Platform  Platform
	Followers int64
	CreatedAt time.Time
	UpdatedAt time.Time
	Tags      []string
}

func NewUp主(id, name string, platform Platform) *Up主 {
	return &Up主{
		ID:        id,
		Name:      name,
		Platform:  platform,
		Followers: 0,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Tags:      make([]string, 0),
	}
}

func (u *Up主) AddTag(tag string) {
	for _, t := range u.Tags {
		if t == tag {
			return
		}
	}
	u.Tags = append(u.Tags, tag)
}

func (u *Up主) UpdateFollowers(count int64) {
	u.Followers = count
	u.UpdatedAt = time.Now()
}

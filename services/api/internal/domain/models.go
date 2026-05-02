package domain

import "time"

type User struct {
	ID         string    `json:"id"`
	TelegramID *int64    `json:"telegram_id,omitempty"`
	Name       string    `json:"name"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type Room struct {
	ID         string    `json:"id"`
	Title      string    `json:"title"`
	Type       RoomType  `json:"type"`
	CreatedBy  string    `json:"created_by"`
	MaxMembers int       `json:"max_members"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type RoomMember struct {
	ID        string       `json:"id"`
	RoomID    string       `json:"room_id"`
	UserID    string       `json:"user_id"`
	Role      MemberRole   `json:"role"`
	Status    MemberStatus `json:"status"`
	CreatedAt time.Time    `json:"created_at"`
}

type RoomMemberUser struct {
	RoomMember
	UserName       string `json:"user_name"`
	UserTelegramID *int64 `json:"user_telegram_id,omitempty"`
}

type TestMember struct {
	ID        string    `json:"id"`
	RoomID    string    `json:"room_id"`
	Name      string    `json:"name"`
	CreatedBy string    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type ActivityGroup struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type Activity struct {
	ID             string    `json:"id"`
	CreatedBy      string    `json:"created_by"`
	ActivityGroupID *string   `json:"activity_group_id,omitempty"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type ActivityWithGroup struct {
	Activity
	Group *ActivityGroup `json:"activity_group,omitempty"`
}

type Voter struct {
	ActorType    SwipeActorType `json:"actor_type"`
	UserID       *string        `json:"user_id,omitempty"`
	UserName     *string        `json:"user_name,omitempty"`
	TestMemberID *string        `json:"test_member_id,omitempty"`
	TestName     *string        `json:"test_name,omitempty"`
	Value        SwipeValue     `json:"value"`
}

type Match struct {
	ID            string    `json:"id"`
	RoomID        string    `json:"room_id"`
	ActivityID    string    `json:"activity_id"`
	MatchedByRule string    `json:"matched_by_rule"`
	LikesCount    int       `json:"likes_count"`
	MembersCount  int       `json:"members_count"`
	CreatedAt     time.Time `json:"created_at"`
}


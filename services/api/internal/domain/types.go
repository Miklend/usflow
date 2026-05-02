package domain

import "time"

type RoomType string

const (
	RoomTypePair  RoomType = "pair"
	RoomTypeGroup RoomType = "group"
)

type MemberRole string

const (
	MemberRoleOwner  MemberRole = "owner"
	MemberRoleMember MemberRole = "member"
)

type MemberStatus string

const (
	MemberStatusActive  MemberStatus = "active"
	MemberStatusInvited MemberStatus = "invited"
	MemberStatusLeft    MemberStatus = "left"
)

type SwipeActorType string

const (
	SwipeActorTypeUser       SwipeActorType = "user"
	SwipeActorTypeTestMember SwipeActorType = "test_member"
)

type SwipeValue string

const (
	SwipeValueLike    SwipeValue = "like"
	SwipeValueDislike SwipeValue = "dislike"
)

type ErrorCode string

const (
	ErrorCodeBadRequest   ErrorCode = "bad_request"
	ErrorCodeUnauthorized ErrorCode = "unauthorized"
	ErrorCodeForbidden    ErrorCode = "forbidden"
	ErrorCodeNotFound     ErrorCode = "not_found"
	ErrorCodeConflict     ErrorCode = "conflict"
	ErrorCodeInternal     ErrorCode = "internal"
)

type AppError struct {
	Code    ErrorCode
	Message string
}

func (e *AppError) Error() string { return e.Message }

func NowUTC() time.Time { return time.Now().UTC() }


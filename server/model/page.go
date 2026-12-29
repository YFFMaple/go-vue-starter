package model

import "starter/common/pagination"

type Query = pagination.Query
type Page = pagination.Page[User]
type AuditPage = pagination.Page[AuditLog]
type LoginPage = pagination.Page[LoginLog]
type FilePage = pagination.Page[File]
type PositionPage[T any] = pagination.Page[T]
type SettingsPage[T any] = pagination.Page[T]
type SessionPage = pagination.Page[OnlineSession]

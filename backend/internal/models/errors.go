package models

import "errors"

var ErrUserNotFound = errors.New("user tidak ditemukan")
var ErrUserAlreadyExists = errors.New("username atau email sudah digunakan")
var ErrInvalidPasswordResetToken = errors.New("token reset password tidak valid atau kedaluwarsa")

package handler

import (
	"errors"
	"strings"

	"moodie-backend/internal/model"
	jwtpkg "moodie-backend/pkg/jwt"
)

type errorResponse struct {
	Code    string
	Message string
}

func mapError(err error) (int, errorResponse) {
	msg := err.Error()

	switch {
	case errors.Is(err, model.ErrNotFound):
		return 404, errorResponse{Code: "NOT_FOUND", Message: "리소스를 찾을 수 없습니다."}
	case errors.Is(err, model.ErrForbidden):
		return 403, errorResponse{Code: "FORBIDDEN", Message: "접근 권한이 없습니다."}
	case errors.Is(err, model.ErrDuplicate):
		if strings.Contains(msg, "email") {
			return 409, errorResponse{Code: "EMAIL_ALREADY_EXISTS", Message: "이미 가입된 이메일입니다."}
		}
		if strings.Contains(msg, "nickname") {
			return 409, errorResponse{Code: "NICKNAME_DUPLICATE", Message: "이미 사용 중인 닉네임입니다."}
		}
		return 409, errorResponse{Code: "DUPLICATE", Message: "이미 존재하는 리소스입니다."}
	case errors.Is(err, model.ErrInvalidInput):
		code := "INVALID_INPUT"
		message := "잘못된 입력입니다."
		if strings.Contains(msg, "emotion") {
			code = "EMOTION_REQUIRED"
			message = "유효한 감정을 선택해주세요."
		} else if strings.Contains(msg, "recorded_at") {
			code = "RECORDED_AT_OUT_OF_RANGE"
			message = "기록 날짜는 과거 14일 이내만 가능합니다."
		} else if strings.Contains(msg, "daily limit") {
			code = "DAILY_LIMIT_EXCEEDED"
			message = "하루 최대 20건까지 기록할 수 있습니다."
		} else if strings.Contains(msg, "language") {
			code = "INVALID_LANGUAGE"
			message = "허용되지 않는 언어 코드입니다."
		} else if strings.Contains(msg, "nickname") {
			code = "INVALID_INPUT"
			message = "닉네임은 2~12자, 한글/영문/숫자/언더스코어만 가능합니다."
		}
		return 400, errorResponse{Code: code, Message: message}
	case errors.Is(err, jwtpkg.ErrTokenExpired):
		return 401, errorResponse{Code: "REFRESH_TOKEN_EXPIRED", Message: "세션이 만료되었습니다. 다시 로그인해주세요."}
	case errors.Is(err, jwtpkg.ErrTokenInvalid):
		return 401, errorResponse{Code: "TOKEN_INVALID", Message: "유효하지 않은 토큰입니다."}
	default:
		return 500, errorResponse{Code: "INTERNAL", Message: "서버 오류가 발생했습니다."}
	}
}

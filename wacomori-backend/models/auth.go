package models

// OTPRequest represents the request to send an OTP
type OTPRequest struct {
	Phone string `json:"phone" binding:"required"`
}

// OTPVerify represents the OTP verification request
type OTPVerify struct {
	Phone string `json:"phone" binding:"required"`
	OTP   string `json:"otp" binding:"required"`
}

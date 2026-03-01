package utils

import (
	"fmt"
	"net/http"
)

const (
	Success     string = "OK"
	SuccessDesc string = "SUCCESS"
)

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string {
	return e.Message
}

type BadRequestError struct {
	Message string
}

func (e *BadRequestError) Error() string {
	return fmt.Sprintf("BadRequest: %s", e.Message)
}

func (e *BadRequestError) StatusCode() int {
	return http.StatusBadRequest
}

type UnauthorizedError struct {
	Message string
}

func (e *UnauthorizedError) Error() string {
	return fmt.Sprintf("Unauthorized: %s", e.Message)
}

func (e *UnauthorizedError) StatusCode() int {
	return http.StatusUnauthorized
}

type ForbiddenError struct {
	Message string
}

func (e *ForbiddenError) Error() string {
	return fmt.Sprintf("Forbidden: %s", e.Message)
}

func (e *ForbiddenError) StatusCode() int {
	return http.StatusForbidden
}

type NotFoundError struct {
	Message string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("NotFound: %s", e.Message)
}

func (e *NotFoundError) StatusCode() int {
	return http.StatusNotFound
}

type ConflictError struct {
	Message string
}

func (e *ConflictError) Error() string {
	return fmt.Sprintf("Conflict: %s", e.Message)
}

func (e *ConflictError) StatusCode() int {
	return http.StatusConflict
}

type UnprocessableError struct {
	Message string
}

func (e *UnprocessableError) Error() string {
	return fmt.Sprintf("UnprocessableEntity: %s", e.Message)
}

func (e *UnprocessableError) StatusCode() int {
	return http.StatusUnprocessableEntity
}

type InternalServerError struct {
	Message string
}

func (e *InternalServerError) Error() string {
	return fmt.Sprintf("InternalServerError: %s", e.Message)
}

func (e *InternalServerError) StatusCode() int {
	return http.StatusInternalServerError
}

type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ValidationErrors struct {
	Errors []ValidationError `json:"errors"`
}

func (e *ValidationErrors) Error() string {
	return "Validation failed"
}

func (e *ValidationErrors) StatusCode() int {
	return http.StatusBadRequest
}

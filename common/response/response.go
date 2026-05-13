package response

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func Ok(w http.ResponseWriter, data interface{}) {
	httpx.OkJson(w, Response{
		Code: 0,
		Msg:  "success",
		Data: data,
	})
}

func OkMsg(w http.ResponseWriter, msg string) {
	httpx.OkJson(w, Response{
		Code: 0,
		Msg:  msg,
	})
}

func Fail(w http.ResponseWriter, code int, msg string) {
	httpx.OkJson(w, Response{
		Code: code,
		Msg:  msg,
	})
}

func Error(w http.ResponseWriter, err error) {
	httpx.OkJson(w, Response{
		Code: -1,
		Msg:  err.Error(),
	})
}

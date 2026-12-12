package main

import (
	"os"
	"strings"
)

// Điểm nối cho các phần mở rộng sau (kiểu số cố định, luồng...).
var extStmtHooks []func(it *Interp, st Stmt, env *Env) (int, bool)
var extExprHooks []func(it *Interp, e Expr, env *Env) (Value, bool)
var extSliceHooks []func(it *Interp, obj Value, lo, hi *int) (Value, bool)

func (it *Interp) execExtMore(st Stmt, env *Env) (int, bool) {
	for _, h := range extStmtHooks {
		if c, ok := h(it, st, env); ok {
			return c, true
		}
	}
	return ctlNone, false
}

func (it *Interp) evalExtMore(e Expr, env *Env) (Value, bool) {
	for _, h := range extExprHooks {
		if v, ok := h(it, e, env); ok {
			return v, true
		}
	}
	return nil, false
}

func (it *Interp) sliceExt(obj Value, lo, hi *int) (Value, bool) {
	for _, h := range extSliceHooks {
		if v, ok := h(it, obj, lo, hi); ok {
			return v, true
		}
	}
	return nil, false
}

// Hàm đăng ký hàm có sẵn (giống 'reg' trong installBuiltins).
type regFn = func(name string, lo, hi int, fn func(it *Interp, a []Value) Value)

var extInstallers []func(it *Interp, reg regFn)

var osExit = os.Exit

// jsonEncodeValue: giá trị -> chuỗi JSON (giá trị không đổi được thì dùng chuỗi hiển thị).
func jsonEncodeValue(it *Interp, v Value) string {
	var sb strings.Builder
	if !dumpJSON(&sb, v, false, 0) {
		return it.toStr(v)
	}
	return sb.String()
}

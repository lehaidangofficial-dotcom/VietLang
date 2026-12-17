package main

import "sync/atomic"

// FnInfo: thông tin tính sẵn cho mỗi hàm/phương thức/lambda.
type FnInfo struct {
	psyms   []Sym // số hiệu của các tham số
	recycle bool  // thân hàm không tạo closure -> Env có thể tái sử dụng sau khi gọi xong
	// kiểu khai báo (mới 1.4); typed = có ít nhất một khai báo kiểu
	typed  bool
	ptypes []*Kieu
	ret    *Kieu
	// mới 1.5: thân hàm có dùng dấu ? (chuyển lỗi lên)
	hasProp bool
	// giai đoạn 3: hàm tổng quát hàm f[T, U: G](...): tên các biến kiểu và ràng buộc (nil nếu không có)
	tparams []string
	tbounds []*Kieu
	// giai đoạn 7: trạng thái dịch ra mã máy (jit_chay.go)
	jit atomic.Pointer[jitTrang]
}

func newFnInfo(params []string, body []Stmt) *FnInfo {
	ps := make([]Sym, len(params))
	for i, p := range params {
		ps[i] = symOf(p)
	}
	return &FnInfo{psyms: ps, recycle: !stmtsMakeClosure(body)}
}

// stmtsMakeClosure: true nếu trong danh sách câu lệnh có thể tạo ra hàm/lớp (giữ tham chiếu tới Env).
// Gặp loại nút lạ thì trả true cho an toàn.
func stmtsMakeClosure(ss []Stmt) bool {
	for _, s := range ss {
		if stmtMakeClosure(s) {
			return true
		}
	}
	return false
}

func stmtMakeClosure(s Stmt) bool {
	switch n := s.(type) {
	case nil:
		return false
	case *Let:
		return exprMakeClosure(n.val)
	case *Assign:
		return exprMakeClosure(n.target) || exprMakeClosure(n.val)
	case *ExprStmt:
		return exprMakeClosure(n.e)
	case *If:
		return exprMakeClosure(n.cond) || stmtsMakeClosure(n.body) || stmtsMakeClosure(n.els)
	case *While:
		return exprMakeClosure(n.cond) || stmtsMakeClosure(n.body)
	case *For:
		return exprMakeClosure(n.a) || exprMakeClosure(n.b) || exprMakeClosure(n.step) || stmtsMakeClosure(n.body)
	case *ForEach:
		return exprMakeClosure(n.it) || stmtsMakeClosure(n.body)
	case *Return:
		return exprMakeClosure(n.e)
	case *Break, *Continue:
		return false
	case *Try:
		return stmtsMakeClosure(n.body) || stmtsMakeClosure(n.handler)
	case *Import:
		return exprMakeClosure(n.path)
	case *FuncDef, *ClassDef:
		return true
	case *Match:
		if exprMakeClosure(n.subj) || stmtsMakeClosure(n.els) {
			return true
		}
		for _, a := range n.arms {
			if exprMakeClosure(a.guard) || stmtsMakeClosure(a.body) {
				return true
			}
		}
		return false
	}
	return true
}

func exprMakeClosure(e Expr) bool {
	switch n := e.(type) {
	case nil:
		return false
	case *Lit, *Var:
		return false
	case *Bin:
		return exprMakeClosure(n.l) || exprMakeClosure(n.r)
	case *Neg:
		return exprMakeClosure(n.e)
	case *Not:
		return exprMakeClosure(n.e)
	case *And:
		return exprMakeClosure(n.l) || exprMakeClosure(n.r)
	case *Or:
		return exprMakeClosure(n.l) || exprMakeClosure(n.r)
	case *Call:
		if exprMakeClosure(n.f) {
			return true
		}
		for _, a := range n.args {
			if exprMakeClosure(a) {
				return true
			}
		}
		return false
	case *Index:
		return exprMakeClosure(n.obj) || exprMakeClosure(n.idx)
	case *Dot:
		return exprMakeClosure(n.obj)
	case *ListLit:
		for _, a := range n.items {
			if exprMakeClosure(a) {
				return true
			}
		}
		return false
	case *DictLit:
		for i := range n.keys {
			if exprMakeClosure(n.keys[i]) || exprMakeClosure(n.vals[i]) {
				return true
			}
		}
		return false
	case *Lambda:
		return true
	case *Coalesce:
		return exprMakeClosure(n.l) || exprMakeClosure(n.r)
	case *Propagate:
		return exprMakeClosure(n.e)
	}
	return true
}

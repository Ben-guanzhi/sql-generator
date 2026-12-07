package utils

import "testing"

// 冒烟测试（EVOLVE-BASELINE B8）：注入检查与表名抽取是 SQL 生成服务的入口逻辑，
// 它们一旦静默失效，上层会把危险语句当普通语句发出去。
func TestCheckSQLInjectionFlagsDangerousStatements(t *testing.T) {
	dangerous := []string{
		"DROP TABLE users",
		"DELETE FROM users WHERE 1=1",
		"UNION SELECT password FROM accounts",
		"1; WAITFOR DELAY '0:0:5'",
		"SELECT * FROM users -- comment",
	}
	for _, sql := range dangerous {
		if ok, reason := CheckSQLInjection(sql, []string{"SELECT", "INSERT", "UPDATE", "DELETE"}); ok {
			t.Errorf("CheckSQLInjection(%q) 放行，理由 %q", sql, reason)
		}
	}
}

// CheckSQLInjection 要求调用方先声明允许的操作类型（白名单），再检查危险模式。
// 不声明就一律拒——这是它的契约，测试按契约写。
func TestCheckSQLInjectionAllowsPlainSelect(t *testing.T) {
	ok, reason := CheckSQLInjection("SELECT id, name FROM customers WHERE status = 'paid'", []string{"SELECT"})
	if !ok {
		t.Errorf("声明了 SELECT 仍被拦: %s", reason)
	}
	// 未声明操作类型时一律拒绝（默认拒绝）。
	if ok, _ := CheckSQLInjection("SELECT 1", nil); ok {
		t.Error("未声明允许操作却放行了")
	}
}

func TestExtractTableNames(t *testing.T) {
	got := ExtractTableNames("SELECT * FROM orders JOIN customers ON orders.cid = customers.id")
	joined := ""
	for _, n := range got {
		joined += n + ","
	}
	for _, want := range []string{"orders", "customers"} {
		if !contains(got, want) {
			t.Errorf("ExtractTableNames 缺 %q，得到 %v", want, got)
		}
	}
	if len(got) == 0 {
		t.Fatal("没有抽出任何表名")
	}
}

func TestSanitizeSQLStripsComments(t *testing.T) {
	got := SanitizeSQL("SELECT 1 -- trailing comment")
	if contains([]string{got}, "--") {
		t.Errorf("注释没被清掉: %q", got)
	}
}

func TestEncryptRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	cipher, err := Encrypt("hello", key)
	if err != nil {
		t.Fatal(err)
	}
	plain, err := Decrypt(cipher, key)
	if err != nil {
		t.Fatal(err)
	}
	if plain != "hello" {
		t.Errorf("往返后 = %q", plain)
	}
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

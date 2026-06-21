#!/bin/bash
set -e

TARGET="vendor/github.com/tranhaonguyendev/za-go/zalo.go"

if ! grep -q "func (z \*ZaloAPI) GetSession()" "$TARGET"; then
  cat >> "$TARGET" << 'EOF'

// GetSession exposes auth session cookies — local patch
func (z *ZaloAPI) GetSession() map[string]string {
	return z.auth.GetSession()
}
EOF
  echo " Patched GetSession() vào $TARGET"
else
  echo " Đã có patch, bỏ qua"
fi
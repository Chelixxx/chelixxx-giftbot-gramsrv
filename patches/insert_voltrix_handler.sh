#!/bin/sh
set -eu

target="/src/internal/rpc/messages_send.go"
tmp="/tmp/messages_send.go.voltrix"

awk '
BEGIN { count = 0 }
{
  if ($0 ~ /^func \(r \*Router\) onMessagesSendMessage\(/) {
    count++
    print
    print "\tif updates, handled, err := r.tryVoltrixWallet(ctx, req); handled || err != nil {"
    print "\t\treturn updates, err"
    print "\t}"
    next
  }
  print
}
END {
  if (count != 1) {
    print "Expected exactly one onMessagesSendMessage handler, found " count > "/dev/stderr"
    exit 42
  }
}
' "$target" > "$tmp"

mv "$tmp" "$target"

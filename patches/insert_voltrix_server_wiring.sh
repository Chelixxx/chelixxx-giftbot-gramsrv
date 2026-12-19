#!/bin/sh
set -eu

stars_file="/src/internal/app/stars/service.go"
stars_tmp="/tmp/service.go.voltrix"
awk '
BEGIN { count=0 }
{
  print
  if ($0 == "\tpurchaseStore store.StarsPurchaseStore") {
    print "\tvoltrixStore  store.VoltrixStore"
    count++
  }
}
END {
  if (count != 1) {
    print "Expected one Stars purchaseStore field, found " count > "/dev/stderr"
    exit 42
  }
}
' "$stars_file" > "$stars_tmp"
mv "$stars_tmp" "$stars_file"

main_file="/src/cmd/telesrv/main.go"
main_tmp="/tmp/main.go.voltrix"
awk '
BEGIN { store_count=0; option_count=0 }
{
  if ($0 ~ /starsPurchaseStore := postgres.NewStarsPurchaseStore\(/) {
    print
    print "\tvoltrixStore := postgres.NewVoltrixStore(pool)"
    store_count++
    next
  }
  if ($0 ~ /stars.WithPurchaseStore\(starsPurchaseStore\)\)/) {
    sub(/stars.WithPurchaseStore\(starsPurchaseStore\)\)/, "stars.WithPurchaseStore(starsPurchaseStore), stars.WithVoltrixStore(voltrixStore))")
    print
    print "\trunVoltrixMarketSnapshotWorker(ctx, voltrixStore, logger)"
    option_count++
    next
  }
  print
}
END {
  if (store_count != 1 || option_count != 1) {
    print "Expected one Stars store and one Stars service option injection; found " store_count " and " option_count > "/dev/stderr"
    exit 42
  }
}
' "$main_file" > "$main_tmp"
mv "$main_tmp" "$main_file"

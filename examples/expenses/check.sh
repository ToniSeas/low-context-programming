# check.sh                      both finished programs: the checks that fail, and their own tests
# check.sh check <folder> <n>   the checks that fail after n requests, as a JSON list
# check.sh test <folder>        the program's own tests. Code 9 when it has none
case "$1" in
  check) cd /example && go run check.go "$2" "$3" ;;
  test) cd "$2" && { find . -name '*_test.go' | grep -q . || exit 9; } && go test ./... ;;
  *)
    for version in without with; do
      cp -r "/example/$version" "/tmp/$version"
      echo "== $version LCP"
      echo "Checks that fail: $(sh "$0" check "/tmp/$version" 4)"
      sh "$0" test "/tmp/$version" >/tmp/tests 2>&1
      case $? in 0) echo "Its own tests pass" ;; 9) echo "It has no tests" ;; *) cat /tmp/tests ;; esac
    done ;;
esac

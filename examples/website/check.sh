# check.sh                      both finished sites: the checks that fail, and their own tests
# check.sh check <folder> <n>   the checks that fail after n requests, as a JSON list
# check.sh test <folder>        the site's own tests. Code 9 when it has none
case "$1" in
  check) cd "$2" && rm -rf dist && cp /example/check.mjs /tmp
    if astro build >/tmp/log 2>&1; then node /tmp/check.mjs "$3"; else echo '["it builds"]'; fi ;;
  test) cd "$2" && { find . -name '*.test.*' -not -path './node_modules/*' | grep -q . || exit 9; } && npm test ;;
  *)
    for version in without with; do
      cp -r "/example/$version" "/tmp/$version"
      echo "== $version LCP"
      echo "Checks that fail: $(sh "$0" check "/tmp/$version" 4)"
      sh "$0" test "/tmp/$version" >/tmp/tests 2>&1
      case $? in 0) echo "Its own tests pass" ;; 9) echo "It has no tests" ;; *) cat /tmp/tests ;; esac
    done ;;
esac

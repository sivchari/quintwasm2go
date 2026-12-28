module counter {
  var n: int
  action init = n' = 9007199254740992
  action step = n' = n + 1
  invariant positive = n > 0
}

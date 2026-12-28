module pick {
  var n: int
  action init = n' = 0
  action add(amount: int): bool = n' = n + amount
  action step = { nondet amount = Set(1, 2, 3).oneOf() add(amount) }
  invariant zero = n == 0
}

proc isLeapYear*(year: int): bool =
  var leap: bool
  if    year mod 400 == 0 or year mod 4 == 0 and year mod 100 != 0: leap = true
  else: leap = false
  return leap
  discard

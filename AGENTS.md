# Tests

Put tests in `package <name>_test`, not in the package under test. Import that package and exercise the behaviour a caller can see: exported functions, the commands they run, and the files they write. Do not call unexported helpers or inspect internal state.

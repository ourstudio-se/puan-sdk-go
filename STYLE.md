# Engineering style

Applies to code written or reviewed in this repo.

## Design

- YAGNI. Build only what is needed now. No options, abstractions, or indirection for needs that do not exist yet.
- Have clear boundaries and avoid implicit coupling.
- Readability and maintainability come before conciseness or performance, unless a performance requirement says otherwise.
- Remove duplication in the code you are touching when the copies change for the same reason. Pieces that only look alike stay separate.
- Don't use deprecated fields, functions or API methods.

## Functions

- Write small functions. Each should do one thing.
- Break up long functions doing many things into smaller ones.

### Naming

In addition to general naming rules:

- An argument is part of the function name. `insert(car Car)` is better than `insertCar(car Car)`.
- The struct owning the function is part of the name. `carRepository.Get` is better than `carRepository.getCar()`.

### Separate data transformation from orchestration

A function usually does one of these things:

- Calculate or transform data.
- Coordinate calls to storage, APIs, or other functions.

It shouldn't do both.

**Bad**
```
func storeKeys(keys []string) error {
	keysLower := make([]string, len(keys))
	for i, key := range keys {
		keysLower[i] = strings.ToLower(key)
	}

	return store(keysLower)
}
```

**Good**
```
func storeKeys(keys []string) error {
	keysLower := toLower(keys)

	return store(keysLower)
}

func toLower(keys []string) []string {
	keysLower := make([]string, len(keys))
	for i, key := range keys {
		keysLower[i] = strings.ToLower(key)
	}

	return keysLower
}
```

### Prefer immutable functions

Prefer functions that do not mutate their inputs.

**Bad**
```
func toLower(keys []string) {
	for i, key := range keys {
		keys[i] = fistrings.ToLower(key)
	}
}
```

**Good**
```
func toLower(keys []string) []string {
	keysLower := make([]string, len(keys))
	for i, key := range keys {
		keysLower[i] = strings.ToLower(key)
	}

	return keysLower
}
```

### Testing

- Write unit tests for functions that mutates or transforms data.
- Usually, unit tests for leaf functions (function that don't call other functions) are enough. 
  Only add tests for other functions when needed.

## Formatting

- Obey formatting and lint rules.
- Follow the surrounding code, even when it differs from standard style guides. 
  Keep each file consistent.

## Naming

- Balance below opposing directions for clear, concise names.
	- Names should explain the code as clearly as possible.
	- Names should be as short as possible.
- Simpler words are better. `Get` is better than `Acquire`.
- Temporal and historical words stay out of names: "New", "Old",
  "Legacy", "Unified", "Improved", "Enhanced", "Wrapper". When one tempts
  you, find a name for the thing's purpose; ask only when no good name
  exists.
- Use consistent names. Consistent naming within a file trumps consistency
  in the project as a whole.

## Comments

- Only comment where the code is not obvious or a business rule needs pointing
  out. Prefer a clearer name or a smaller function over a comment that
  restates the code.
- Keep existing comments that explain why something exists, even through a
  refactor. A comment describing code that no longer exists goes with that
  code. Otherwise remove a comment only when you can prove it is wrong.

## Testing

- Prefer many small unit tests to fewer large ones.
- A test function should test a single thing. To test many things, write many functions with the same setup.
- Fake data whenever it is possible and doesn't reduce readability.
- Avoid mocks. Instead, isolate what you want to test in a function without dependencies, and test that.
- Only add the smallest set of tests that proves behavior. Avoid redundant scenarios.

## Observability

- Log meaningful technical details internally.

## Security considerations

- Sanitize user inputs thoroughly.
- Parameterize database queries.
- Don't leak internal or sensitive information in client responses.

# GO-lang specific guidelines

- Follow the [Uber Go style guide](https://github.com/uber-go/guide/blob/master/style.md).

## Error handling

- Avoid panics (reserve for truly exceptional cases).
- Use `github.com/go-errors/errors` to wrap errors from external libraries and preserve stack traces.
- Wrap errors with context using `errors.WrapPrefix` if it is an error from `github.com/go-errors/errors`.

## Testing

- It is generally enough to use `assert.Error` or `assert.NoError` instead of validating the specific error message. An exception is when we want to validate error content for branching logic.

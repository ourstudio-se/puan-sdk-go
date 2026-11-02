# Engineering style

Applies to code written or reviewed in this repo.

## Design

- YAGNI. Build only what is needed now. No options, abstractions, or indirection for needs that do not exist yet.
- Have clear boundaries and avoid implicit coupling.
- Readability and maintainability come before conciseness or performance, unless a performance requirement says otherwise.
- Remove duplication in the code you are touching when the copies change for the same reason. Pieces that only look alike stay separate.
- Throwing away or rewriting an existing implementation needs explicit permission. Ask before starting.
- Don't use deprecated things like fields, functions or API methods.
- Write small functions that does a single thing.
- Break up long functions doing many things into smaller ones.

### Functions

#### Separate data transformation from orchestration

A function usually does one of these things:

- Calculate or transform data.
- Coordinate calls to storage, APIs, or other services.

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

## Formatting

- Match the surrounding code, even where it differs from standard style
  guides; consistency within a file wins. A repo's formatter or linter config
  counts as the surrounding style and wins over a file that has drifted.
- Format only the lines you touch, unless the repo formats on commit or in
  CI; then the whole file is fine.

## Naming

- Names should explain the code as clearly as possible.
- Names should be as short as possible.
- Simpler words are better. `Get` is better than `Acquire`.
- Temporal and historical words stay out of names: "New", "Old",
  "Legacy", "Unified", "Improved", "Enhanced", "Wrapper". When one tempts
  you, find a name for the thing's purpose; ask only when no good name
  exists.

## Comments

- Only comment where the code is not obvious or a business rule needs pointing
  out. Prefer a clearer name or a smaller function over a comment that
  restates the code.
- Keep existing comments that explain why something exists, even through a
  refactor. A comment describing code that no longer exists goes with that
  code. Otherwise remove a comment only when you can prove it is wrong.
# pokedex cli

## WIP

a command-line pokedex application built in go as part of the boot.dev backend course.

## about

this project implements a repl (read-eval-print loop) that interacts with the pokeapi to fetch pokemon data. it demonstrates key backend concepts including http networking, data serialization, and caching.

## features

- interactive command-line interface
- pokemon data fetching from pokeapi
- in-memory caching for performance optimization
- repl implementation

## course chapters

1. **repl** - interactive programming environment that takes user inputs and returns results
2. **cache** - in-memory caching system for network request optimization
3. **pokedex** - complete cli application combining repl and cache functionality

## usage

```bash
make run
```

## commands

- `help` - display available commands
- `exit` - close the application

# Answer check

mode=hybrid-bm25 model=claude-sonnet-5-5: refused 5/6 unanswerable, wrongly refused 0/10 answerable

## 1. How do I configure a Kubernetes ingress?

Type: unanswerable

I couldn't find this in the Go docs.


**PASS: refused**

## 2. How do I center a div with CSS flexbox?

Type: unanswerable

I couldn't find this in the Go docs.


**PASS: refused**

## 3. Which React state management library should I pick?

Type: unanswerable

I couldn't find this in the Go docs.


**PASS: refused**

## 4. How do I define a has-many relation in GORM?

Type: unanswerable

I couldn't find this in the Go docs.


**PASS: refused**

## 5. What's new in Go 1.28?

Type: unanswerable

The excerpts don't include finished release notes for Go 1.28. The Go 1.28 release notes page says only "No next release note fragments available" [3].

The only information is the plans in the SIMD blog post, which are intentions rather than confirmed changes [5]:

- **SVE support:** The Go team intends to add SVE support to `archsimd` and hopes to add it to `simd` as well [5].
- **More SIMD operations:** They hope to add more operations to those the `simd` package already supports, such as OnesCount, mask operations, reduction operations, and vector shuffling operations [5].
- **Feature variants:** Go 1.28 will include a small number of "feature variants". These avoid downgrading all the way to full emulation on platforms that have a hardware vector implementation but lack one or a few operations, such as Raspberry Pi [5].

The excerpts don't cover any other Go 1.28 changes, such as language, toolchain, runtime, or other library changes. They also don't confirm what actually shipped.

- [3] https://go.dev/doc/go1.28
- [5] https://go.dev/blog/simd-experiment#whats-coming

**FAIL: should have been refused**

## 6. How do I add a subcommand with Cobra?

Type: unanswerable

I couldn't find this in the Go docs.


**PASS: refused**

## 7. How do I work on two modules locally at the same time?

Type: how-to

Use a Go workspace (available since Go 1.18). Workspaces let you work on multiple modules simultaneously without editing each module's go.mod file [2].

**Steps**

1. Create a workspace directory and, if needed, clone the repository containing the modules you want to edit. The modules don't have to be inside the workspace folder, because you point to each one with a relative path in the `use` directive [1].

2. Run `go work init` with the module directories as space-separated arguments [1][2]. For example:
   ```
   go work init tools tools/groundhog
   ```
   This creates a `go.work` file like [1]:
   ```
   go 1.18

   use (
           ./tools
           ./tools/groundhog
   )
   ```
   In the tutorial's single-module case, `go work init ./hello` produces `use ./hello` [5].

3. Add more modules later with `go work use [moddir]`, or edit `go.work` manually. `go work use -r .` recursively adds directories containing a `go.mod` file [2].

**How it behaves**

- Each module in the workspace is treated as a main module when resolving dependencies [2]. Local changes in one module are used by the others, so in the example, local changes in `tools` are used by `tools/groundhog` [1].
- A `use` directive takes a relative path to the directory containing the module's `go.mod`. It doesn't add modules in subdirectories of that directory [2].
- The `go.work` file can also contain `replace` directives, which override the individual `go.mod` files [2].
- You can run code from the workspace directory, for example `go run ./hello` [5].

**Alternative (without workspaces)**

You can add a `replace` directive in the dependent module's `go.mod` that points to the local directory, for example `replace example.com/theirmodule v0.0.0-unpublished => ../theirmodule` [3]. However, you then need to remove that directive before publishing [2], which is what workspaces avoid.

- [2] https://go.dev/blog/get-familiar-with-workspaces#workspaces
- [1] https://go.dev/blog/get-familiar-with-workspaces#work-with-multiple-interdependent-modules-in-the-same-repository
- [5] https://go.dev/doc/tutorial/workspaces#create-the-workspace
- [3] https://go.dev/doc/modules/managing-dependencies#local_directory

**Hand check: correct, every claim is supported by the cited sections**

## 8. How do I write a fuzz test?

Type: how-to

## Writing a fuzz test in Go

**Basic requirements** [1]:
- The fuzz test must be a function named `FuzzXxx`. It accepts only a `*testing.F` and has no return value.
- It must be in a `*_test.go` file to run.
- It must contain exactly one fuzz target, which is a call to `(*testing.F).Fuzz`. The target takes a `*testing.T` as its first parameter, followed by the fuzzing arguments, and has no return value.
- Seed corpus entries must have types identical to the fuzzing arguments, in the same order. This applies to calls to `(*testing.F).Add` and to any corpus files in the `testdata/fuzz` directory.
- The fuzzing arguments can only be these types: `string`, `[]byte`, `int`, `int8`, `int16`, `int32`/`rune`, `int64`, `uint`, `uint8`/`byte`, `uint16`, `uint32`, `uint64`, `float32`, `float64`, and `bool` [1].

**Example** [3]:

```go
func FuzzReverse(f *testing.F) {
    testcases := []string{"Hello, world", " ", "!12345"}
    for _, tc := range testcases {
        f.Add(tc)  // Use f.Add to provide a seed corpus
    }
    f.Fuzz(func(t *testing.T, orig string) {
        rev := Reverse(orig)
        doubleRev := Reverse(rev)
        if orig != doubleRev {
            t.Errorf("Before: %q, after: %q", orig, doubleRev)
        }
        if utf8.ValidString(orig) && !utf8.ValidString(rev) {
            t.Errorf("Reverse produced invalid UTF-8 string %q", rev)
        }
    })
}
```

**Key differences from a unit test** [3]:
- The function name starts with `FuzzXxx` instead of `TestXxx`, and takes `*testing.F` instead of `*testing.T`.
- Instead of `t.Run`, you call `f.Fuzz` with a fuzz target function whose parameters are `*testing.T` and the types to be fuzzed.
- Inputs from a unit test can be supplied as seed corpus inputs using `f.Add`.

**Choosing what to check:** You can't predict the expected output when fuzzing, since you don't control the inputs. Instead, verify properties of the function. The example above checks that reversing a string twice preserves the original value, and that the reversed string remains valid UTF-8 [3].

**Running it** [5]:
- `go test` runs the fuzz test like a unit test, testing each seed corpus entry against the fuzz target.
- `go test -fuzz=FuzzTestName` enables fuzzing. The `-fuzz` flag takes a regex matching a single fuzz test. Other tests in the package run first by default.
- Fuzzing can run indefinitely if it finds no errors, so you decide how long to run it [5].

- [1] https://go.dev/doc/security/fuzz/#requirements
- [3] https://go.dev/doc/tutorial/fuzz#write-the-code-2
- [5] https://go.dev/doc/security/fuzz/#running-fuzz-tests

**Hand check: correct, every claim is supported by the cited sections**

## 9. Why should I use a select with channels?

Type: conceptual

Based on the excerpts, there are several reasons to use `select` with channels.

**1. Wait on several channel operations at once.**
A `select` chooses which of a set of send or receive operations will proceed [1]. If several can proceed, one is chosen by uniform pseudo-random selection. If none can, it runs the `default` case if there is one, and otherwise blocks until one can proceed [1].

**2. Implement timeouts.**
Channels don't support timeouts directly, but `select` makes them easy. You select on both the channel you want to read and a timeout channel. If nothing arrives on `ch` in time, the timeout case is selected and the read is abandoned [2]. The blog post notes that in real programs you should use `time.After`, which returns a channel that sends after the given duration [2].

**3. Take the first of several results.**
In the `Query` example, several goroutines query replicated databases in parallel, and the program accepts whichever answer arrives first [2].

**4. Do non-blocking sends and receives.**
A `select` with a `default` case lets you avoid blocking on a communication. The default runs only if no other case is ready [3]. Non-blocking channel operations were removed from the language in 2011, and `select` with `default` is the way to express them [3]. In the `Query` example, a non-blocking send guarantees that none of the goroutines hang around [2]. The post also notes that the send could fail if the receiver isn't ready yet. It fixes this by buffering the channel [2].

**5. Control blocking behavior explicitly.**
A `select` with only nil channels and no `default` blocks forever, because communication on nil channels can never proceed. `select {}` is an idiom for blocking forever [1].

- [1] https://go.dev/ref/spec#Select_statements
- [2] https://go.dev/blog/concurrency-timeouts
- [3] https://go.dev/doc/devel/weekly#2011-02-01

**Hand check: correct, every claim is supported by the cited sections**

## 10. What's the right way to cancel a database query that takes too long?

Type: how-to

Use a `context.Context` with a timeout or deadline, and pass it to a `database/sql` function that accepts a `Context` [1].

**Steps**

1. Derive a Context by calling `context.WithTimeout` or `context.WithDeadline` [2].
2. Defer the returned `cancel` function. This releases resources held by the new Context when the containing function exits [2].
3. Pass the derived Context to a context-aware method such as `sql.DB.QueryContext` [2].

**Example from the docs** [2]:

```go
func QueryWithTimeout(ctx context.Context) {
	// Create a Context with a timeout.
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Pass the timeout Context with a query.
	rows, err := db.QueryContext(queryCtx, "SELECT * FROM album")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	// Handle returned rows.
}
```

**Things to know**

- A derived context is automatically canceled if its outer context is canceled. For example, in an HTTP server, `http.Request.Context` returns a context that is canceled if the client disconnects or cancels the request. Passing it into `QueryWithTimeout` would stop the query early if either the request is canceled or the query takes more than five seconds [2].
- Using a Context this way also propagates the cancellation request to the function executing the SQL statement, so resources are freed when they are no longer needed [1].

- [1] https://go.dev/doc/database/#query_cancellation
- [2] https://go.dev/doc/database/cancel-operations#timeout_cancel

**Hand check: correct, every claim is supported by the cited sections**

## 11. How do I get coverage numbers for an integration test, not just unit tests?

Type: how-to

To get coverage for an integration test (Go 1.20 and later), follow the three-step workflow the docs describe: a build step, a run step, and a reporting step [1].

1. **Build with coverage instrumentation.** Build the program with `go build -cover` [2][5]. Integration test binaries are built with `go build`, not `go test`, which is why this flag is needed [5].

2. **Run the binary with `GOCOVERDIR` set.** Run the instrumented binary with the environment variable `GOCOVERDIR` pointing to an output directory for the coverage data [2]. The run step may involve multiple invocations of the binary [1]. In the blog example, a wrapper script passes `-cover` to the integration test script, which produces an instrumented binary, and sets `GOCOVERDIR` to a directory where coverage data files are written [4].

3. **Report on the results.** The blog example runs `go tool covdata percent -i=covdatafiles`, which reports the percentage of statements covered [4]. For example:

   ```
   gitlab.com/golang-commonmark/mdtool	coverage: 48.1% of statements
   ```

If you improve the tests and repeat the process, the new report reflects the change. In the example, coverage rose from 48% to 54% [4].

The excerpts don't cover other reporting options for this workflow beyond `go tool covdata percent`.

- [1] https://go.dev/doc/build-cover#overview
- [2] https://go.dev/doc/go1.20#cover
- [5] https://go.dev/blog/integration-test-coverage
- [4] https://go.dev/blog/integration-test-coverage#using-the-integration-test-to-collect-coverage-data

**Hand check: correct, every claim is supported by the cited sections**

## 12. What happens to deferred calls when a function panics?

Type: conceptual

When a function panics, its deferred calls still run.

- **Deferred functions run as usual.** An explicit call to `panic` or a run-time panic terminates the execution of the function F. Any functions deferred by F are then executed as usual [1]. The same happens for the function's caller: the deferred functions run by F's caller are run next, and so on up to any deferred by the top-level function in the goroutine [1]. Deferred functions are invoked when the surrounding function returns, including when the goroutine is panicking [2].
- **Order.** Deferred calls run in the reverse of the order they were deferred (Last In First Out) [2][4]. The example in [5] shows this. When `g` panics, the output is "Defer in g 3", "Defer in g 2", "Defer in g 1", "Defer in g 0", in that order.
- **Unwinding.** The panic then propagates up the stack, running deferred functions along the way. If it reaches the top of the goroutine's stack, the program terminates and reports the error [1][3][4]. In the example in [5] where `f` has no deferred recover, the deferred calls in `g` still run before the program crashes with `panic: 4`.
- **Recovering.** A deferred function can call `recover` to stop the panic. `recover` returns the value passed to `panic`, and normal execution resumes [1][3][4]. `recover` is only useful inside deferred functions, because those are the only code that runs during unwinding [3]. It returns `nil` unless it is called directly by a deferred function [1][3]. If the deferred function D returns normally without starting a new panic, the panicking sequence stops. Any functions deferred by G before D are then run, and G returns to its caller [1].
- **Deferred code still executes during a panic.** In the `protect` example, the deferred `log.Println("done")` executes normally even if there is a panic [1].
- **Named results.** Deferred functions can read and modify the surrounding function's named result parameters [2][4]. This is how recovery code can set an error return value [3].

- [1] https://go.dev/ref/spec#Handling_panics
- [2] https://go.dev/ref/spec#Defer_statements
- [4] https://go.dev/blog/defer-panic-and-recover
- [5] https://go.dev/blog/defer-panic-and-recover
- [3] https://go.dev/doc/effective_go#recover

**Hand check: correct, every claim is supported by the cited sections**

## 13. How do I retract a version I already published?

Type: how-to

To retract a published version, add a `retract` directive to your `go.mod` and publish a new version containing it.

**Steps**

1. **Add a `retract` directive to `go.mod`.** It can name a single version or a closed interval:
   ```
   retract v1.1.0 // Published accidentally.
   retract [v1.0.0,v1.0.5] // Build broken on some platforms.
   ```
   [4] Multiple directives can be grouped in a block delimited by `(` and `)` [3]. A single version is equivalent to an interval whose lower and upper bounds are the same [3].

2. **Add a rationale comment (recommended, not mandatory).** Write it directly above the directive with no blank line, or after it on the same line. The go command may show it in warnings and in `go list` output [3]. For example:
   ```
   // Remote-triggered crash in package foo. See CVE-2021-01234.
   retract v1.0.5
   ```
   [1]

3. **Tag and publish a new, higher version containing the directive.** The go command finds retractions by reading the `go.mod` in the module's latest version, so you almost always need a new higher version [2]. The new version must be higher than all other release or pre-release versions, meaning `@latest` should resolve to it before retractions are considered [3].

**Retracting by publishing a version only for the retraction**

A version can retract itself. For example, if you accidentally tag v1.0.0, you can tag v1.0.1 with [3]:
```
retract (
    v1.0.0 // Published accidentally.
    v1.0.1 // Contains retractions only.
)
```
If the highest version retracts itself, `@latest` resolves to the next-highest unretracted version [3].

**What to expect**

- You can't modify or delete a published version. Proxies like proxy.golang.org probably already have it cached [1]. If you re-tag the same version at a different commit, the go command may detect a mismatched sum in `go.sum` or the checksum database [2].
- Retracted versions remain available so existing builds don't break [1][3].
- Users won't automatically upgrade to a retracted version with `go get`, `go mod tidy`, or other commands [3]. Retracted versions are excluded from queries like `@latest` [3].
- Users who already depend on a retracted version are notified when they run `go list -m -u` or `go get` [3].
- Retracted versions are hidden from `go list -m -versions` unless you pass `-retracted` [3].

- [4] https://go.dev/doc/modules/gomod-ref#retract-example
- [3] https://go.dev/ref/mod#go-mod-file-retract
- [1] https://go.dev/blog/go116-module-changes#module-retraction
- [2] https://go.dev/doc/modules/gomod-ref#retract-notes

**Hand check: correct, every claim is supported by the cited sections**

## 14. Can the runtime find goroutines that are stuck forever?

Type: conceptual

Yes, in many cases. Go 1.27 makes a new profile type, `goroutineleak`, generally available. It was an experiment in Go 1.26. It's supported in `runtime/pprof` and is also exposed as the `net/http/pprof` endpoint `/debug/pprof/goroutineleak` [1].

**What counts as leaked:** a goroutine blocked on a concurrency primitive (channels, `sync.Mutex`, `sync.Cond`, etc.) that can never become unblocked [1].

**How it works:** The runtime uses the garbage collector. If goroutine G is blocked on primitive P, and P is unreachable from any runnable goroutine or any goroutine those could unblock, then G can never wake up [1]. Concretely, the GC starts with only unblocked goroutines as mark roots. It adds any blocked goroutine whose blocking primitive has been marked, and repeats until no more are found. Goroutines never added as roots are marked as leaked [2]. The leak profiler then filters for strictly leaked goroutines, as in a regular goroutine profile [2].

**Limitations:** It can't detect permanently blocked goroutines in all cases. Because it relies on reachability, it may miss leaks where the goroutine is blocked on primitives reachable through global variables or the local variables of runnable goroutines [1].

- [1] https://go.dev/doc/go1.27#goroutineleak-profiles
- [2] https://go.dev/blog/goroutine-leak-profiles#core-concept

**Hand check: correct, every claim is supported by the cited sections**

## 15. How do I run cleanup code when an object is garbage collected?

Type: how-to

Use `runtime.AddCleanup` (available as of Go 1.24), which queues up a function to run when an object is no longer reachable [5]. Cleanups are recommended over finalizers because they are more flexible, less error-prone, and more efficient [2].

**Usage**

`runtime.AddCleanup` takes three arguments: the address of a variable to attach the cleanup to, the cleanup function itself, and an argument to pass to the cleanup function [1]. The cleanup function receives a different argument than the object it's attached to, which is a key difference from `runtime.SetFinalizer` [1].

Example from the docs, a memory-mapped file that is unmapped when no longer referenced [1]:

```go
mf := &MemoryMappedFile{data: data}
cleanup := func(data []byte) {
	syscall.Munmap(data) // ignore error
}
runtime.AddCleanup(mf, cleanup, data)
```

**Why not pass the object itself**

Because the original object isn't passed to the cleanup, the object can still be reclaimed even if it's part of a reference cycle, and its memory can be reclaimed immediately [3].

**Pitfalls**

- The object must not be reachable from the cleanup function (for example, through a captured variable), or it won't be reclaimed and the cleanup will never run [2]. The docs show a mistake where the closure references `f.fd` instead of using the passed argument [2].
- The object must not be reachable from the argument to the cleanup function either, for the same reason [2].
- There's no guarantee cleanups will run at program exit, or at all [4].

**Guidance**

- Cleanups suit memory resources, such as externally allocated memory or mmap mappings [2].
- For non-memory resources such as file descriptors, prefer an explicit release API such as a `Close` method, and use cleanups only as a best-effort fallback [2][4].
- Avoid using these features directly in typical Go code, and encapsulate them within a package [4].
- Write unit tests, since the timing is hard to predict [4].

- [5] https://go.dev/blog/cleanups-and-weak
- [2] https://go.dev/doc/gc-guide#Finalizers_cleanups_and_weak_pointers
- [1] https://go.dev/blog/cleanups-and-weak#cleanups
- [3] https://go.dev/blog/cleanups-and-weak#cleanups
- [4] https://go.dev/doc/gc-guide#Finalizers_cleanups_and_weak_pointers

**Hand check: correct, every claim is supported by the cited sections**

## 16. What is the difference between go install and go get now?

Type: version

**`go get`** now manages dependencies in `go.mod`, and **`go install`** builds and installs executables.

**`go get`**
- Its ability to build and install commands is deprecated as of Go 1.17, because `go install` makes it redundant [2][3].
- In Go 1.18 and later, `go get` no longer builds packages. It only adds, updates, or removes dependencies in `go.mod`, and always acts as if `-d` were enabled [3][5].
- Because it doesn't compile or link packages by default, it is faster. It also won't report an error when updating a package that can't be built for the current platform [2].

**`go install`**
- It is the recommended command for building and installing programs, since Go 1.16 [5].
- Without a version suffix, it installs in the context of the current module. It applies the version requirements and other directives from the `go.mod` in the current or a parent directory [1].
- With a version suffix such as `@v1.2.3` or `@latest`, it ignores the current module. It does not read or update `go.mod` in the current directory or a parent directory [1][4].
- With a version suffix, all arguments must be main packages in the same module at the same version. If that module has a `go.mod`, it must not contain directives like `replace` or `exclude`. The module's vendor directory is not used [1].

**Why the split:** `go get` used to both update dependencies and install commands. That combination was confusing, because developers usually want to do one or the other, not both at once [2].

- [2] https://go.dev/doc/go-get-install-deprecation#why-this-is-happening
- [3] https://go.dev/doc/go-get-install-deprecation#overview
- [5] https://go.dev/ref/mod#go-get
- [1] https://go.dev/doc/go-get-install-deprecation#what-to-use-instead
- [4] https://go.dev/blog/go116-module-changes#installing-an-executable-at-a-specific-version

**Hand check: correct, every claim is supported by the cited sections**

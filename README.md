# goku: distributed key-value store in Go

Work in progress, but it's testable today using:

```
go run .
brew install redis
redis-cli -p 6380
```

Goku speaks RESP, so you can use it with redis-cli:

```
> redis-cli -p 6380
127.0.0.1:6380> SET foo bar
OK
127.0.0.1:6380> GET foo
"bar"
```

That's all it can do for now: SET and GET. Like I said, it's a work in progress! 


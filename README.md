# Scale
`scale` is a simple utility that scales tasks horizontally across multiple systems.

## Getting Started
Setup the Redis instance:
```shell
docker run --name scale-queue -p 6379:6379 -d redis
```

Then we have to create a `config.json`:
```json
{
  "server": "localhost:6379",
  "password": "",
  "db": 0
}
```

Build the `scale` utility:
```shell
go build -o build/scale cmd/main.go
```

## Usage
To start a `scale` worker you can use the following command:
```shell
scale pop
```

You can also start a `scale` worker with multiple threads:
```shell
scale pop 20
```
This will start the worker with 20 threads.

To send a command to the `scale` workers, you can use the `push` command:
```shell
scale push 'echo "Hello World"'
```
The result of the command will be displayed in the terminal.

You can also push multiple commands or tasks to the queue:
```shell
scale push "__host__:./hosts.txt" "ping -c 1 __host__"
```
This will ping every entry in the `./hosts.txt` file.
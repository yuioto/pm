projectName := "pm"

run:
    go build -o {{ projectName }} cmd/pm/main.go

clean:
    rm *.example.kdl

gen:
    go generate ./...

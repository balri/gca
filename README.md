# Build + run example
```
go mod tidy
go build ./...
go run ./examples/get-unloved
```

# Rebuild & Test
```
go build ./pkg/gca
go test ./pkg/gca
```

# Commit Changes
```
git checkout main
git status
git add .
git commit -m "Some changes I made"
git push origin main
git tag v0.1.0
git push origin v0.1.0
```

# Use it in other projects
```
go get github.com/balri/gca@v0.1.0
```
then:
```
import "github.com/balri/gca/pkg/gca"
```

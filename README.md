# README

- [README](#readme)
  - [Project Layout](#project-layout)

## Project Layout

**_Layer_**:

```plaintext
       +------------+
       |  Receiver  |
       +------------+
              |
              V
       +------------+
       |     App    |
       +------------+
         /         \
        /           \
       V             V
+------------+   +------------+
| Repository |   |  Storage   |
+------------+   +------------+
```

- `api`: gRPC Protocol Buffers file
- `build`: docker file
- `cmd`: App entrypoint
- `config`: App Config
- `deployment`: deployment config
- `doc`: document
- `internal/receiver`: Router and request incoming part, business logic layer
- `internal/app`: business logic layer
- `internal/repository/{repo}/entity.go`: object in
- `internal/repository/model.go`: structure for database
- `internal/repository/repository.go`: repository layer
- `internal/injector`: dependency injector
- `internal/service`: service basic setting

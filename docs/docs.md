# migrate cmd example

migrate create -ext sql -dir ./migrations -seq init
migrate -database "postgres://mdrobynin:@localhost:5432/mdrobynin?sslmode=disable" -path ./migrations up

# run with db example

go run cmd/gophermart/main.go -d "host=localhost user=mdrobynin password= dbname=mdrobynin sslmode=disable"
go run cmd/gophermart/main.go -f "./file_storage.json"

# mockgen example

mockgen -destination=mocks/mock_service.go -package=mocks github.com/m-drobynin/go-musthave-diploma/internal/service UsersService,OrdersService,WithdrawalsService
mockgen -destination=mocks/mock_storage.go -package=mocks github.com/m-drobynin/go-musthave-diploma/internal/storage UsersDBProvider,OrdersDBProvider,WithdrawalsDBProvider

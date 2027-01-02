migrate:
	 migrate create -ext sql -dir migrations -seq intial_schema
up:
	migrate -source file://migrations -database "postgresql://postgres:postgres@localhost:5432/dilectus_db?sslmode=disable" -verbose up
down:
	migrate -source file://migrations -database "postgresql://postgres:postgres@localhost:5432/dilectus_db?sslmode=disable" -verbose down -all
sqlc:
	sqlc generate
run:
	air

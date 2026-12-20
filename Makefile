createdb:
	docker exec -it postgres-18 createdb --username=greenlight --owner=root greenlight

dropdb:
	docker exec -it postgres-18 dropdb greenlight

migrateup:
	migrate -path=db/migrations -database="postgres://greenlight:greenlight@localhost:5431/greenlight?sslmode=disable" -verbose up

migratedown:
	migrate -path=db/migrations -database="postgres://greenlight:greenlight@localhost:5431/greenlight?sslmode=disable" -verbose down

checkversion:
	migrate -path=db/migrations -database="postgres://greenlight:greenlight@localhost:5431/greenlight?sslmode=disable" version

.PHONY: createdb dropdb migrateup migratedown checkversion
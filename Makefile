createdb:
	docker exec -it postgres-18 createdb --username=greenlight --owner=root greenlight

dropdb:
	docker exec -it postgres-18 dropdb greenlight
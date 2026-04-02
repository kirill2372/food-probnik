up:
	docker compose up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

migrate-up:
	MSYS_NO_PATHCONV=1 docker compose exec migrate migrate \
	-path=/migrations \
	-database "postgres://postgres:postgres@food-postgres:5432/food_probnik?sslmode=disable" \
	up

migrate-down:
	MSYS_NO_PATHCONV=1 docker compose exec migrate migrate \
	-path=/migrations \
	-database "postgres://postgres:postgres@food-postgres:5432/food_probnik?sslmode=disable" \
	down
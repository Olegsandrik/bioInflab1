run-app:
	# сборка образа в контейнер
	docker build -t bio-inf-image .
	# поднятие контейнера
	docker-compose -f docker-compose.yaml up
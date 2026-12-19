.PHONY: docker-build docker-run docker-compose

docker-build:
	docker build --network host -t $(IMAGE) .

docker-run: docker-build
	docker run --rm -p 8081:8081 -v $(PWD)/config.example.yaml:/etc/webhook/config.yaml $(IMAGE)

docker-compose:
	docker compose up -d --build

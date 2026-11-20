.PHONY: all image

IMAGE ?= gokicker-protoc

all: image
	docker run --rm \
		-u "$$(id -u):$$(id -g)" \
		-v "$$(pwd):/work" \
		$(IMAGE) \
		--go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		kicker.proto

image:
	docker build -t $(IMAGE) .

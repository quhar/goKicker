all:
	protoc -I/usr/local/include -I. \
		-I${GOPATH}/src \
        -I${GOPATH}/src \
        --go_out=plugins=grpc:. \
        *.proto
	go generate .

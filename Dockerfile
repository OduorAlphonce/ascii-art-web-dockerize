FROM golang:1.25

RUN mkdir -p /home/ascii-art-web-dockerize

WORKDIR /home/ascii-art-web-dockerize

COPY . .

RUN go build -o app

EXPOSE 8080

CMD ["./app"]
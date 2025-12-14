FROM ubuntu:latest

WORKDIR /app

COPY web ./web
COPY todo-linux .

EXPOSE 7540

ENV TODO_PORT=:7540 TODO_DBFILE=scheduler.db TODO_PASSWORD=12345

CMD ["./todo-linux"]
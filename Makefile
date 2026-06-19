up:
	docker-compose up --build -d

down:
	docker-compose down -v

logs:
	docker-compose logs -f

ps:
	docker-compose ps

crash-leader:
	curl -s -X POST http://localhost:9000/crash/leader

crash-node:
	curl -s -X POST http://localhost:9000/crash/$(id)

revive:
	curl -s -X POST http://localhost:9000/revive-all

partition:
	curl -s -X POST http://localhost:9000/partition/$(id)

heal:
	curl -s -X POST http://localhost:9000/heal

write:
	curl -s -X POST http://localhost:9000/write \
		-H "Content-Type: application/json" \
		-d '{"key":"$(key)","value":"$(val)"}'

read:
	curl -s "http://localhost:9000/read?key=$(key)"

state:
	curl -s http://localhost:9000/cluster-state

node-state:
	curl -s http://localhost:800$(id)/state

test:
	cd raft && go test -mod=mod ./...

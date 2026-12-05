.PHONY: update
update:
	go get -u ./...

.PHONY: start
start:
	docker compose up --build -d

.PHONY: docker
docker:
	docker buildx bake -f docker-compose.build.yml --push

SUBDIRS := catalog inventory checkout

.PHONY: test mocks $(SUBDIRS)

test:
	@for dir in $(SUBDIRS); do \
		echo "==> Running tests in $$dir"; \
		$(MAKE) -C $$dir test || exit 1; \
	done

mocks:
	@for dir in $(SUBDIRS); do \
		$(MAKE) -C $$dir mocks || exit 1; \
	done

IMG_1000 := bioinf/closest1000
IMG_100  := bioinf/find100
DATA_DIR := $(CURDIR)/data

ifeq ($(OS),Windows_NT)
  WIN_PWD := $(shell pwd -W 2>NUL)
  DATA_MOUNT := $(WIN_PWD)/data:/data
else
  DATA_MOUNT := $(DATA_DIR):/data
endif

BUILD_FLAGS := $(if $(NO_CACHE),--no-cache,)

.PHONY: all pipeline clean

all: pipeline

pipeline:
	@mkdir -p "$(DATA_DIR)"
	@test -f "$(DATA_DIR)/input.fasta" || (echo "ERROR: $(DATA_DIR)/input.fasta не найден" && exit 1)
	@test -f "$(DATA_DIR)/input.txt"   || (echo "ERROR: $(DATA_DIR)/input.txt не найден" && exit 1)

	# build & run closest1000
	docker build $(BUILD_FLAGS) -f cmd/closest1000/Dockerfile -t $(IMG_1000) .
	docker run --rm -v "$(DATA_MOUNT)" $(IMG_1000)

	@test -f "$(DATA_DIR)/closest_1000.tsv" || (echo "ERROR: closest_1000.tsv не появился" && exit 1)

	# build & run find100
	docker build $(BUILD_FLAGS) -f cmd/find100/Dockerfile -t $(IMG_100) .
	docker run --rm -v "$(DATA_MOUNT)" $(IMG_100)

	@echo "OK: готово."
	@echo " - $(DATA_DIR)/closest_1000.tsv"
	@echo " - $(DATA_DIR)/closest_100.tsv"
	@echo " - $(DATA_DIR)/closest_100_sequences.txt"

clean:
	@rm -f "$(DATA_DIR)/closest_1000.tsv" "$(DATA_DIR)/closest_100.tsv" "$(DATA_DIR)/closest_100_sequences.txt"
	@echo "Очистка завершена."

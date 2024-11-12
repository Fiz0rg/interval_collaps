BINARY=dist/time_app
SRC=main.go


LOGFILE=logfile.log

run: $(BINARY)
	echo "[$$(date '+%Y-%m-%d %H:%M:%S')] Run script" >> $(LOGFILE)
	./$(BINARY) >> $(LOGFILE) 2>&1
	@if [ $$? -eq 0 ]; then \
		echo "[$$(date '+%Y-%m-%d %H:%M:%S')] Script successfully executed" >> $(LOGFILE); \
	else \
		echo "[$$(date '+%Y-%m-%d %H:%M:%S')] Script error" >> $(LOGFILE); \
	fi

$(BINARY): $(SRC)
	echo "Building $(BINARY)..."
	mkdir -p dist
	/usr/local/go/bin/go build -o $(BINARY) $(SRC)



.PHONY: runtest
runtest:
	gotestsum --format=short -- -v ./... | grep -v "\[no test files\]"


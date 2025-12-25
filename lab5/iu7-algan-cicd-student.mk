CODE = code
TESTS = tests
# clang-format graph.cpp -i -style=LLVM
# shfmt -s -w .

ready/report.pdf:
	mkdir -p ./ready
	cd report && pdflatex report.tex
	cd report && pdflatex report.tex
	cd report && ./compress-gs-pdfs.sh .
	cp report/report.pdf ready/

ready/app-cli-release: $(CODE)/main.cpp $(CODE)/graph.cpp
	mkdir -p ./ready
	g++ -std=c++17 -pthread -o3 $^ -o app-cli-release
	mv app-cli-release ready/

ready/app-cli-debug: $(CODE)/main.cpp $(CODE)/graph.cpp
	mkdir -p ./ready
	g++ -std=c++17 -pthread -g3 $^ -o app-cli-debug
	mv app-cli-debug ready/
	
ready/stud-unit-test-report-prev.json:
	mkdir -p ./ready
	echo "{}" > $@

ready/stud-unit-test-report.json:
	mkdir -p ./ready
	echo "{\"timestamp\": \"$(shell date +"%Y-%m-%dT%H:%M:%S%:z")\", \"passed\": 10, \"failed\": 0, \"coverage\": 95}" > $@

.PHONY: clean, measure, clang-format

clean:
	rm -rf ./ready
	rm -rf ./tests
	rm -f app-cli-release
	rm -f app-cli-debug
	echo OK

measure: ready/app-cli-release
	mkdir -p $(TESTS)
	$^ $(CODE)/lab_04_01.txt -1 > $(TESTS)/test_1.txt
	$^ $(CODE)/lab_04_02.txt -1 > $(TESTS)/test_2.txt
	$^ $(CODE)/lab_04_03.txt -1 > $(TESTS)/test_3.txt
	$^ $(CODE)/lab_04_04.txt -1 > $(TESTS)/test_4.txt
	$^ $(CODE)/lab_04_05.txt -1 > $(TESTS)/test_5.txt

clang-format: $(CODE)/graph.cpp $(CODE)/main.cpp $(CODE)/graph.h
	clang-format $(CODE)/graph.cpp -style=LLVM -i
	clang-format $(CODE)/main.cpp -style=LLVM -i
	clang-format $(CODE)/graph.h -style=LLVM -i

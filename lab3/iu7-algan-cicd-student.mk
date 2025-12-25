ready/report.pdf:
	mkdir -p ./ready
	cd report && pdflatex report.tex
	cd report && pdflatex report.tex
	cd report && ./compress-gs-pdfs.sh .
	cp report/report.pdf ready/
	
.PHONY: clean
clean:
	rm -rf ./ready
	echo OK

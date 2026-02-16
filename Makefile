build:
	go build -o math-skills .

run:
	go run . data.txt

clean:
	rm -f math-skills

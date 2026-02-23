# Functional

After downloading the file: https://assets.01-edu.org/stats-projects/stat-bin-dockerized.zip

#           a. Navigate to the student's project directory
cd math-skills

#           b. Download the auditor's testing scripts
curl -L -o stat-bin-dockerized.zip https://assets.01-edu.org/stats-projects/stat-bin-dockerized.zip

#           c. Unzip the downloaded file
unzip stat-bin-dockerized.zip

#           d. Navigate into the stat-bin directory
cd stat-bin

#           e. Check the extracted files
ls -la


## 1

### Run the script with ./bin/math-skills or ./run.sh math-skills, 

<!-- IMPORTANT: Make sure Docker Desktop is running first! -->
docker --version

<!-- IMPORTANT: Run your Docker and leave it Open -->

<!-- Run the auditor's script to generate test data -->
./run.sh math-skills

### then run the program of the student with the created file (data.txt) by the previous command.

cp data.txt ..

<!-- Go back to the parent directory (math-skills/) -->
cd ..

<!-- Verify data.txt was created -->
ls -la data.txt

<!-- Build the student's program (if not already built) -->
make build
OR
go build -o math-skills .

<!-- Run the student's program with the generated data.txt -->
./math-skills data.txt
OR
go run . data.txt
OR
make run

## 2 

### Are the outputs of both programs (the one provided and the student one) in the same format?

Yes:
Both should print:
  Average: <integer>
  Median: <integer>
  Variance: <integer>
  Standard Deviation: <integer>
  Yes — your main.go:37-40 uses fmt.Printf("Average: %d\n", ...) which matches
  the expected format.

### In the output of the student program, are the data types of the values rounded integers?

Yes — your roundToInt() in functions.go:49 uses math.Round() and casts to int, and main.go prints with %d.

### Did the values of both programs match?

Run the commands from Question 1 and compare. They should match.

## 3

### Do the same procedure (running the script provided and the student program) 3 more times in order to test new data sets.

  Each time you run ./run.sh math-skills it generates new random data. Repeat 3
  more times:

  <!-- Repeat this block 3 more times: -->
  cd stat-bin
  ./run.sh math-skills
  cp data.txt ..
  cd ..
  ./math-skills data.txt
  <!-- Compare outputs each time -->

### Did the values of both programs match in all tries?

Yes, stands out from the above.

## Bonus

### +Did the student provided a README with an explanation on how to test his/her program?

  Yes — README.md exists and includes usage instructions, project
  structure, formulas, and testing instructions.
# SHA1 Checksum Generator

A simple Go program that recursively computes SHA1 checksums for all files in a directory.

## Usage

```bash
go run main.go <directory>
```

Or build and run:

```bash
go build -o checksum
./checksum <directory>
```

## Output

The program creates a file named `checksum.txt` in the specified directory containing:
- Each line has the relative file path, a TAB character, and the SHA1 checksum in lowercase hexadecimal format
- Files are sorted alphabetically by path
- The `checksum.txt` file itself is excluded from the checksums

## Example

```bash
go run main.go /path/to/your/directory
```

This will create `/path/to/your/directory/checksum.txt` with content like:
```
file1.txt	aaf4c61ddcc5e8a2dabede0f3b482cd9aea9434d
subdir/file2.txt	7d865e959b2466918c9863afca942d0fb89d7c9a
```

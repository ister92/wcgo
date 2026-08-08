# wcgo

Counts unique words in a text file and prints the most frequent ones.
A word is a maximal run of Unicode letters and digits, folded to lower
case, so `Shell`, `shell` and `SHELL` land in the same bucket.

```
go run . notes.txt --top 5
```

The table prints the token total, the number of distinct words, and the
requested rows ordered by count, with ties sorted alphabetically. Add
`--json` for the same report in machine readable form.

```
git clone https://github.com/ister92/wcgo
go test ./...
```

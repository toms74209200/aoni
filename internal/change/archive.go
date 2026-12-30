package change

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"io"
	"iter"
	"strings"
	"time"
)

const largestFile = 1_000_000

func ParseArchive(parents []CommitRef, archives iter.Seq2[Blob, error], clones iter.Seq2[Blob, error], at time.Time, stream io.Writer) (map[SharedLine]struct{}, error) {
	type reading struct {
		content []byte
		fresh   [][]byte
		lines   int
	}
	var header strings.Builder
	fmt.Fprintf(&header, "feature done\ncommit refs/aoni/archiving\nmark :1\ncommitter aoni <> %d +0000\ndata 18\nArchive telemetry\n\n", at.Unix())
	follows, followed := "from", map[CommitID]bool{}
	for _, parent := range parents {
		if followed[parent.Commit] {
			continue
		}
		fmt.Fprintf(&header, "%s %s\n", follows, parent.Commit)
		follows, followed[parent.Commit] = "merge", true
	}
	if _, err := fmt.Fprintf(stream, "%sdeleteall\n", header.String()); err != nil {
		return nil, err
	}
	number := 0
	write := func(content []byte) error {
		number++
		_, err := fmt.Fprintf(stream, "M 100644 inline %s/%04d.jsonl\ndata %d\n%s\n", at.UTC().Format("02"), number, len(content), content)
		return err
	}
	var file bytes.Buffer
	gather := func(read reading) error {
		for _, line := range read.fresh {
			line = append(bytes.TrimSuffix(line, []byte("\n")), '\n')
			if file.Len() > 0 && file.Len()+len(line) > largestFile {
				if err := write(file.Bytes()); err != nil {
					return err
				}
				file.Reset()
			}
			file.Write(line)
		}
		return nil
	}
	held := map[SharedLine]struct{}{}
	for _, source := range []struct {
		files iter.Seq2[Blob, error]
		put   func(reading) error
	}{{files: archives, put: func(read reading) error {
		if len(read.fresh) < read.lines {
			return gather(read)
		}
		return write(read.content)
	}}, {files: clones, put: gather}} {
		for blob, err := range source.files {
			if err != nil {
				return nil, err
			}
			read := reading{}
			for line, err := range blob.Lines() {
				if err != nil {
					return nil, err
				}
				read.content, read.lines = append(read.content, line...), read.lines+1
				told := SharedLine(sha256.Sum256(bytes.TrimSuffix(line, []byte("\n"))))
				if _, double := held[told]; double {
					continue
				}
				held[told] = struct{}{}
				read.fresh = append(read.fresh, line)
			}
			if err := source.put(read); err != nil {
				return nil, err
			}
		}
	}
	if file.Len() > 0 {
		if err := write(file.Bytes()); err != nil {
			return nil, err
		}
	}
	if _, err := io.WriteString(stream, "get-mark :1\nreset refs/aoni/archiving\n\ndone\n"); err != nil {
		return nil, err
	}
	return held, nil
}

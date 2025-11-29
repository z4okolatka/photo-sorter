package main

import (
	"encoding/csv"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/barasher/go-exiftool"
)

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func valid(name string) bool {
	mp4 := strings.HasSuffix(strings.ToLower(name), ".mp4")
	mov := strings.HasSuffix(strings.ToLower(name), ".mov")
	return mp4 || mov
}

type PhotoEntry struct {
	Path     string
	Name     string
	DateTime time.Time
}

type LogEntry struct {
	Tag      string
	DateTime time.Time
}

func getArg(idx int) string {
	raw, err := filepath.Abs(os.Args[idx])
	if err != nil {
		panic(err)
	}
	return raw
}

func getLogEntries(path string) (res []LogEntry) {
	file, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	reader := csv.NewReader(file)
	reader.Comma = ';'
	records, err := reader.ReadAll()
	if err != nil {
		panic(err)
	}
	for _, v := range records {
		tag, rawTime := v[0], v[1]
		time, err := time.Parse("2006-01-02T15:04:05.000Z", rawTime)
		if err != nil {
			panic(err)
		}
		res = append(res, LogEntry{
			Tag:      tag,
			DateTime: time,
		})
	}
	return
}

func getPhotoEntries(in, out string) (res []PhotoEntry) {
	et, err := exiftool.NewExiftool()
	if err != nil {
		panic(err)
	}

	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	}

	walk := func(path string, d fs.DirEntry, err error) error {
		name := d.Name()
		if !valid(name) {
			return nil
		}
		data := et.ExtractMetadata(path)
		for _, v := range data {
			for key := range v.Fields {
				if key != "CreateDate" {
					continue
				}
				raw, err := v.GetString(key)
				if err != nil {
					continue
				}
				dt, err := time.ParseInLocation("2006:01:02 15:04:05", raw, loc)
				if err != nil {
					continue
				}
				res = append(res, PhotoEntry{
					Path:     path,
					Name:     name,
					DateTime: dt.Add(time.Hour * 12),
				})
			}
		}

		return nil
	}

	if err := filepath.WalkDir(in, walk); err != nil {
		fmt.Printf("error while walking a dir: %v\n", err)
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].DateTime.Before(res[j].DateTime)
	})

	return
}

func main() {
	logPath := getArg(1)
	inPath := getArg(2)
	outPath := getArg(3)
	os.Mkdir(outPath, 0700)

	logs := getLogEntries(logPath)
	photos := getPhotoEntries(inPath, outPath)

	for _, photo := range photos {
		l := sort.Search(len(logs), func(i int) bool {
			return !logs[i].DateTime.Before(photo.DateTime)
		})
		var folder string
		if l == 0 {
			folder = "Unknown"
		} else {
			folder = logs[l-1].Tag
		}

		tagFolder := filepath.Join(outPath, folder)
		os.MkdirAll(tagFolder, 0700)
		err := os.Rename(photo.Path, filepath.Join(tagFolder, photo.Name))
		if err != nil {
			panic(err)
		}
	}
}

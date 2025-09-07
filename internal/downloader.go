package internal

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// Writer is a custom io.Writer to track progress
type Writer struct {
	file           *os.File
	total          int64
	downloaded     int64
	lastUpdateTime time.Time
}

// Write implements the io.Writer interface
func (w *Writer) Write(p []byte) (n int, err error) {
	n, err = w.file.Write(p)
	if err != nil {
		return n, err
	}
	w.downloaded += int64(n)
	return n, nil
}

func Downloader(link string) error {
	timeStart := time.Now()
	fmt.Printf("start at %s\n", timeStart)
	resp, err := http.Get(link)
	if err != nil {
		return err
	}

	var mbValue float64 = float64(resp.ContentLength) / (1024 * 1024)
	fmt.Printf("sending request, awaiting response... status %s\n", resp.Status)
	fmt.Printf("content-size: %d [~%.2f MB]\n", resp.ContentLength, mbValue)
	filename, err := cutFilename(link)
	if err != nil {
		return err
	}
	fmt.Printf("saving file to: .%s\n", filename)

	file, err := os.Create("." + filename)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := &Writer{
		file:  file,
		total: resp.ContentLength,
	}

	//start a goroutine to update the progress bar
	done := make(chan struct{})
	go func() {
		bardwidth := 50
		for {
			select {
			case <-done:
				return
			default:
				progress := float64(writer.downloaded) / float64(writer.total)
				fileWidth := int(progress * float64(bardwidth))
				emptyWidth := bardwidth - fileWidth
				percentage := int(progress * 100)

				//Add the speed calculation
				speed := 0.0
				if time.Since(writer.lastUpdateTime) > 0 {
					bytesSinceLastUpdate := writer.downloaded
					if writer.lastUpdateTime.IsZero() {
						bytesSinceLastUpdate = writer.downloaded
					} else {
						bytesSinceLastUpdate = writer.downloaded
					}
					speed = (float64(bytesSinceLastUpdate) / (1024 * 1024)) / time.Since(timeStart).Seconds()
				}

				filled := strings.Repeat("=", fileWidth)
				empty := strings.Repeat(" ", emptyWidth)
				fmt.Printf("\rProgress: [%s%s] %d%% (%2.f MB/s)", filled, empty, percentage, speed)
				time.Sleep(5 * time.Microsecond)
			}
		}
	}()

	_, err = io.Copy(writer, resp.Body)
	if err != nil {
		close(done)
		return err
	}

	close(done)
	fmt.Println()
	fmt.Printf("Downloaded [%s]\n", link)
	fmt.Printf("Finished at %s\n", time.Now().Format("2006-01-02 15:04:05"))
	defer resp.Body.Close()
	return nil
}

func cutFilename(link string) (string, error) {
	index := strings.LastIndex(link, "/")
	if index == -1 || index == len(link)-1 {
		return "", errors.New("Bad link format")
	}
	filename := link[index:]
	return filename, nil
}

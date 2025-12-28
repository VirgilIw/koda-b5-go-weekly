package number2

import (
	"io"
	"net/http"
	"sync"
)

func WebFetcher(url string, fc chan string, wg *sync.WaitGroup) {
	defer wg.Done()
	//
	resp, err := http.Get(url)
	if err != nil {
		fc <- "error request: " + err.Error()
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fc <- "error read body: " + err.Error()
		return
	}

	fc <- string(body)
}

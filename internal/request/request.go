package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
	ParserState ParserState
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type ParserState int

const (
	initialized ParserState = iota
	done
)

const bufferSize = 8

func (r *Request) parse(data []byte) (int, error) {
	if r.ParserState == initialized {
		parsedrl, index, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		} else if index == 0 {
			return 0, nil
		} else {
			r.RequestLine = parsedrl
			r.ParserState = done

			return index, nil
		}
	}

	if r.ParserState == done {
		return 0, fmt.Errorf("error: trying to read data in a done state")
	} else {
		return 0, fmt.Errorf("error: unknown state")
	}
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)

	removedData := make([]byte, bufferSize)

	readToIndex := 0

	newRequest := Request{ParserState: initialized}

	for newRequest.ParserState == initialized {
		if len(buf) == readToIndex {
			biggerbuf := make([]byte, len(buf)*2)

			copy(biggerbuf, buf)

			buf = biggerbuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if err == io.EOF {
				newRequest.ParserState = done
				break
			}
			return &Request{}, fmt.Errorf("error: can't read buffer")
		}

		readToIndex += n

		index, err := newRequest.parse(buf)
		if err != nil {
			return &Request{}, fmt.Errorf("can't parse data")
		}

		copy(removedData, buf)

		readToIndex -= index
	}

	return &newRequest, nil
}

func parseRequestLine(s string) (RequestLine, int, error) {
	if strings.Index(s, "\r\n") == -1 {
		return RequestLine{}, 0, nil
	}

	httpmsg := strings.Split(s, "\r\n")

	rlValues := strings.Split(httpmsg[0], " ")

	if len(rlValues) == 3 {
		newRL := RequestLine{
			Method:        rlValues[0],
			RequestTarget: rlValues[1],
			HttpVersion:   strings.TrimPrefix(rlValues[2], "HTTP/"),
		}

		if newRL.Method != strings.ToUpper(rlValues[0]) {
			return RequestLine{}, 0, fmt.Errorf("Wrong casing")
		}

		if newRL.HttpVersion != "1.1" {
			return RequestLine{}, 0, fmt.Errorf("Wrong version")
		}

		return newRL, strings.Index(s, "\r\n") + 2, nil

	} else {
		return RequestLine{}, 0, fmt.Errorf("Wrong number of Request line values")
	}
}

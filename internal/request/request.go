package request

import (
	"fmt"
	"io"
	"strings"

	"github.com/srbelk/httpServer/internal/headers"
)

type Request struct {
	RequestLine RequestLine
	ParserState ParserState
	Headers     headers.Headers
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

type ParserState int

const (
	initialized ParserState = iota
	requestStateParsingHeaders
	done
)

const bufferSize = 8

func (r *Request) parse(data []byte) (int, error) {
	totalBytesParsed := 0
	for r.ParserState != done {
		n, err := r.parseSingle(data[totalBytesParsed:])
		if err != nil {
			return 0, err
		}
		totalBytesParsed += n
		if n == 0 {
			break
		}
	}
	return totalBytesParsed, nil

}

func RequestFromReader(reader io.Reader) (*Request, error) {
	buf := make([]byte, bufferSize)

	readToIndex := 0

	newRequest := Request{ParserState: initialized, Headers: headers.NewHeaders()}

	for newRequest.ParserState != done {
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

		index, err := newRequest.parse(buf[:readToIndex])
		if err != nil {
			return &Request{}, fmt.Errorf("can't parse data")
		}

		copy(buf, buf[index:])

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

func (r *Request) parseSingle(data []byte) (int, error) {
	if r.ParserState == initialized {
		parsedrl, n, err := parseRequestLine(string(data))
		if err != nil {
			return 0, err
		} else if n == 0 {
			return 0, nil
		} else {
			r.RequestLine = parsedrl
			r.ParserState = requestStateParsingHeaders

			return n, nil
		}
	}

	if r.ParserState == requestStateParsingHeaders {
		n, isdone, err := r.Headers.Parse(data)
		if err != nil {
			return 0, err
		}

		if isdone {
			r.ParserState = done
		}

		return n, nil
	}

	if r.ParserState == done {
		return 0, fmt.Errorf("error: trying to read data in a done state")
	} else {
		return 0, fmt.Errorf("error: unknown state")
	}
}

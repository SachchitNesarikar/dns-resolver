package main

import (
	"errors"
	"regexp"
	"strings"
)

var (
	result        = regexp.MustCompile(`(?s);; ANSWER SECTION:.*?\n\n`)
	domain_extrct = regexp.MustCompile(`^([^\s]+)\.`)
	ip_extrct     = regexp.MustCompile(`\s+([^\s]+)$`)
)

func ParseDNSResponse(qry, rawResponse string) (string, []string, error) {
	sec := result.FindString(rawResponse)
	if sec == "" {
		return "", nil, errors.New("DNS answer sec not found")
	}

	res := strings.Split(strings.TrimSpace(sec), "\n")
	if len(res) < 2 {
		return "", nil, errors.New("DNS answer sec is empty")
	}

	result1 := res[1]
	mtch := domain_extrct.FindStringSubmatch(result1)
	if len(mtch) < 2 {
		return "", nil, errors.New("failed to extract domain from DNS answer")
	}

	rDomain := mtch[1]
	if rDomain != qry {
		return "", nil, errors.New("resolved domain does not match query")
	}

	var rIP []string
	for _, line := range res[1:] {
		if strings.Contains(line, "\tA\t") {
			if ip_mtch := ip_extrct.FindStringSubmatch(line); len(ip_mtch) == 2 {
				rIP = append(rIP, ip_mtch[1])
			}
		}
	}

	return qry, rIP, nil
}

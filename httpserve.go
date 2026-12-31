package main

import (
	"net/http"
	"strconv"
	"time"
)

func httpServe(addr string, up *Upstream) error {
	return http.ListenAndServe(addr, http.HandlerFunc(up.ServeProxy))
}

func itoa(n int) string { return strconv.Itoa(n) }

func deadline(sec int64) time.Time { return time.Now().Add(time.Duration(sec) * time.Second) }

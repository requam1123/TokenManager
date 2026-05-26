package handlers

import (
	"errors"
)

var errNoProviders = errors.New("没有可用的上游供应商")

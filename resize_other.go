//go:build !unix

package main

func watchResize(_ chan<- struct{}) {}

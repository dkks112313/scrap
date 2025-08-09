package main

import (
	"fmt"
	"golang.org/x/net/html"
	"net/http"
	"net/url"
	"strings"
)

const SITE_URL = "https://jobs.techstars.com/"

func newNode(save, new **html.Node) {
	*save = (*save).NextSibling
	*new = *save
}

func main() {
	ur, err := url.JoinPath(SITE_URL, "/jobs")
	if err != nil {
		fmt.Println(err)
		return
	}

	get, err := http.Get(ur)
	if err != nil {
		fmt.Println(err)
		return
	}

	htmlOutput, err := html.Parse(get.Body)
	if err != nil {
		fmt.Println(err)
		return
	}

	// count jobs
	for node := range htmlOutput.Descendants() {
		if node.Attr != nil && node.Attr[0].Val == "results-list-job" {
			var new = node.FirstChild
			for _ = range 5 {
				new = new.FirstChild
			}
			fmt.Println(new.NextSibling.FirstChild.Data)
		}
	}

	// list of jobs
	for node := range htmlOutput.Descendants() {
		if node.Attr != nil && node.Attr[0].Val == "body" {
			save := node.FirstChild.FirstChild.FirstChild.NextSibling
			new := save

			for save != nil {
				new = new.FirstChild.FirstChild.NextSibling.FirstChild.NextSibling.FirstChild
				paths, err := url.Parse(new.Attr[3].Val)
				if err != nil {
					fmt.Println(err)
					return
				}

				if paths.Scheme == "https" {
					fmt.Println(paths.String(), "\n")
					newNode(&save, &new)
					continue
				}

				path, err := url.JoinPath(SITE_URL, new.Attr[3].Val)
				if err != nil {
					return
				}

				newPath := strings.Replace(path, "%23", "#", 1)
				fmt.Println(newPath)
				fmt.Println()

				newNode(&save, &new)
			}
		}
	}
}

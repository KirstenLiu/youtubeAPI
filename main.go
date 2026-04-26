package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"google.golang.org/api/googleapi/transport"
	"google.golang.org/api/youtube/v3"
	"gopkg.in/yaml.v3"
)

type Config struct {
	DeveloperKey string `yaml:"developer_key"`
}

var (
	maxResults = flag.Int64("max-results", 50, "Max YouTube results")
)

const ParsingYear = 2025
// use curl call directly
func main() {
	var config Config
	data, err := os.ReadFile("config.yaml")
	if err != nil {
		log.Fatal(err)
	}
	err = yaml.Unmarshal(data, &config)
	if err != nil {
		log.Fatal(err)
	}

	homeDir := "/Users/kirstenliu/Desktop/jobHunt/2020_jobs/part_time/台經院animation/"
	filepath := homeDir+"YoutubeChannelList_" + strconv.Itoa(ParsingYear)+"_using"
	fmt.Println(filepath)
	file, err := os.Open(filepath)
	if err != nil {
		log.Fatalln("can't open youtube channel list file")
	}
	defer file.Close()

	outFilepath := homeDir+"rawOutput" + strconv.Itoa(ParsingYear)
	fmt.Println(outFilepath)
	outputFile, err := os.OpenFile(outFilepath, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		fmt.Printf("fail to open or create outputfile %v\n, err: %v", outFilepath, err)
		os.Exit(1)
	}
	w := bufio.NewWriter(outputFile)
	defer outputFile.Close()

	excludeFilepath := homeDir + "resultExclude_" + strconv.Itoa(ParsingYear)
	excludeFile, err := os.OpenFile(excludeFilepath, os.O_WRONLY|os.O_CREATE, 0666)
	if err != nil {
		fmt.Printf("fail to open or create excludefile %v\n, err: %v", excludeFilepath, err)
		os.Exit(1)
	}
	defer excludeFile.Close()
	wExclude := bufio.NewWriter(excludeFile)

	scanner := bufio.NewScanner(file)
	cnt, cant := 0, 0
	lineNum := 0
	for scanner.Scan() {
		line := scanner.Text()
		lineNum++
		//fmt.Printf("%v: %v\n", lineNum, line)

		pair := strings.Split(line, ",")
		author := pair[0]
		link := pair[2]
		excludeKeywords := pair[3]
		note := pair[4]
		keywords := []string{}
		
		for _, keyword := range strings.Split(excludeKeywords, "、") {
			keywords = append(keywords, keyword)
		}

		if link[:4] == "null" {
			fmt.Fprintf(w, "%v$ $ $%v$ 無youtube頻道$ $ %v$ %v$\n", lineNum, author, ParsingYear, note)
		} else {
			pre := len("https://www.youtube.com/")

			atLoca := strings.Index(link[pre:], "@")
			if atLoca == -1 {
				fmt.Printf("not handle form: %v, exclude keywords: %v\n", link, keywords)
				
				slashLoca := strings.Index(link[pre:], "/")
				if slashLoca == -1 {
					fmt.Printf("not handle form, without slash as well: %v\n", link)
				}else{
					kind := link[pre : pre+slashLoca]

					id := link[pre+slashLoca+1:]

					if kind == "channel" {
						GetCols(id, kind, ParsingYear, w, wExclude, lineNum, author, keywords, config.DeveloperKey)
					} else if kind == "user" {
						GetCols(id, kind, ParsingYear, w, wExclude, lineNum, author, keywords, config.DeveloperKey)
					} else if kind == "c" {
						cnt++
					} else {
						fmt.Printf("can't handle, not channel/user/c form: %v\n", link)
						cant++
					}
				}
			} else {
				handle := link[pre+atLoca+1:]
				slashLoca := strings.Index(handle, "/")
				if slashLoca != -1 {
					handle = handle[:slashLoca]
				}
				fmt.Printf("handle: %v, keywords: %v\n", handle, keywords)
				url := "https://www.googleapis.com/youtube/v3/channels?part=snippet,contentDetails,statistics&key=" + config.DeveloperKey + "&forHandle=" + handle
				resp, err := http.Get(url)
				if err != nil {
					fmt.Println("err")
					fmt.Println(err)
				}

				defer resp.Body.Close()
				
				body, err := io.ReadAll(resp.Body)
				if err != nil {
					fmt.Println("io read err")
					fmt.Println(err)
				}
				//time.Sleep(2*time.Second)

				var data ChannelsForHandle
				json.Unmarshal(body, &data)
				if data.PageInfo.TotalResults == 0 {
					fmt.Printf("can't find channel for handle: %v\n", handle)
					cant++
					continue
				}
				channelId := data.Items[0].ID
				GetCols(channelId, "channel", ParsingYear, w, wExclude, lineNum, author, keywords, config.DeveloperKey)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatalln("scanner err for readline from youtube channel list file: ", err)
	}

	w.Flush()
	wExclude.Flush()

	fmt.Printf("num of links as /c/ : %v, num can't parsed: %v\n", cnt, cant)
}

func GetCols(channelId string, IdCategory string, year int, w *bufio.Writer, wExclude *bufio.Writer, lineNum int, author string, keywords []string, devKey string) {
	url := ""
	previousY := strconv.Itoa(year - 1)
	nextY := strconv.Itoa(year + 1)

	if IdCategory == "channel" {
		url = "https://www.googleapis.com/youtube/v3/channels?part=snippet,contentDetails&key=" + devKey + "&" + "id=" + channelId + "&publishedAfter=" + previousY + "-12-31T23%3A59%3A59Z&publishedBefore=" + nextY + "-01-01T00%3A00%3A00Z&order=date&maxResults=50"

	} else if IdCategory == "user" {
		url = "https://www.googleapis.com/youtube/v3/channels?part=snippet,contentDetails&key=" + devKey + "&" + "forUsername=" + channelId + "&publishedAfter=" + previousY + "-12-31T23%3A59%3A59Z&publishedBefore=" + nextY + "-01-01T00%3A00%3A00Z&order=date&maxResults=50"
	} else {
		fmt.Printf("Can't parse: %v with category %v\n", channelId, IdCategory)
		return
	}

	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("err")
		fmt.Println(err)
	}

	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("io read err")
		fmt.Println(err)
	}

	var data ChannelList
	json.Unmarshal(body, &data)

	playlistId := data.Items[0].ContentDetails.RelatedPlaylists.Uploads
	nextPageToken := ""
	for {
		url2 := "https://youtube.googleapis.com/youtube/v3/playlistItems?part=snippet&part=contentDetails&maxResults=50&playlistId=" + playlistId + "&pageToken=" + nextPageToken + "&key=" + devKey
		resp2, err := http.Get(url2)
		if err != nil {
			fmt.Println("err")
			fmt.Println(err)
		}

		defer resp2.Body.Close()

		body2, err := io.ReadAll(resp2.Body)
		if err != nil {
			fmt.Println("io read err")
			fmt.Println(err)
		}

		var data2 PlaylistItem
		json.Unmarshal(body2, &data2)

		if data2.PageInfo.TotalResults != 0 {
			for _, item := range data2.Items {
				if item.Snippet.PublishedAt.Before(time.Date(year+1, time.January, 1, 00, 00, 00, 00, time.Local)) && item.Snippet.PublishedAt.After(time.Date(year-1, time.December, 31, 23, 59, 59, 59, time.Local)) {
					link := "https://www.youtube.com/watch?v=" + item.Snippet.ResourceID.VideoID
					title := item.Snippet.Title
					date := item.Snippet.PublishedAt
					description := item.Snippet.Description
					des := strings.Replace(description, "\n", "__", -1)

					urlVideo := "https://www.googleapis.com/youtube/v3/videos?id=" + item.Snippet.ResourceID.VideoID + "&part=contentDetails&key=" + devKey
					respVideo, err := http.Get(urlVideo)
					if err != nil {
						fmt.Println("err")
						fmt.Println(err)
					}
					defer respVideo.Body.Close()
					bodyVideo, err := io.ReadAll(respVideo.Body)
					if err != nil {
						fmt.Printf("urlVideo io read err: %v\n", err)
					}

					var dataVideo Videos
					json.Unmarshal(bodyVideo, &dataVideo)
					
					duration := dataVideo.Items[0].ContentDetails.Duration

					titleHasKeyword := false
					switch author {
						case "均一教育平台":
							keywords = []string{"說明會", "AI", "Talk", "【均一教育平台】", "論壇", "教室", "研習"}
							if CalSeconds(duration) == 0 { //podcast usually longer than 15 mins (and 2025 it only has shorts videos, no animation), and we want to exclude those with podcast format
								titleHasKeyword = true
							}
						case "盜哥Daubro":
							keywords = []string{}
							if CalSeconds(duration) > 60*15 { //podcast usually longer than 15 mins (and 2025 it only has shorts videos, no animation), and we want to exclude those with podcast format
								titleHasKeyword = true
							}
					}

					for _, keyword := range keywords {
						if strings.Contains(title, keyword) && keyword != "" {
							titleHasKeyword = true
							break
						}
					}
					

					if !titleHasKeyword {
						fmt.Fprintf(w, "%v$ $ $%v$ %v$ $%v$ %v$ %v$ %v$ %v$  %v$ $%v\n", lineNum, author, title, date, link, CalSeconds(duration), ParsingYear, duration[2:], CalSeconds(duration), des)
						//fmt.Printf("%v$ $ $%v$ %v$ $%v$ %v$ %v$ %v$ %v$  %v$ $%v\n", lineNum, author, title, date, link, CalSeconds(duration), ParsingYear, duration[2:], CalSeconds(duration), des)
					}else{
						fmt.Fprintf(wExclude, "%v$ $ $%v$ %v$ $%v$ %v$ %v$ %v$ %v$  %v$ $%v\n", lineNum, author, title, date, link, CalSeconds(duration), ParsingYear, duration[2:], CalSeconds(duration), des)
					}
				}
			}
			nextPageToken = data2.NextPageToken
			if nextPageToken == "" {
				break
			}
		}
		if nextPageToken == "" {
			break
		}
	}
}

func CalSeconds(input string) int {
    //1H16M27S
	
	//36M56S

	//57S

	//3M
	if input[len(input)-1] == 'M' {
		input = input[:len(input)-1]
		input = input[2:]
		m, _ := strconv.Atoi(input)
		return 60 * m
	}

	input = input[:len(input)-1]
	input = input[2:]

	total := 0
	locaM, locaH := -1, -1

	for idx, c := range input {
		if c == 'M' {
			locaM = idx
		}

		if c == 'H' {
			locaH = idx
		}
	}

	if locaM != -1 {
		s, _ := strconv.Atoi(input[locaM+1:])
		m, _ := strconv.Atoi(input[:locaM])
		h := 0
		if locaH != -1 {
			h, _ = strconv.Atoi(input[:locaH])
		}

		total = h*3600 + m*60 + s
		return total
	} else {
		s, _ := strconv.Atoi(input)
		return s
	}

}

// just for trying youtube API before, not using
func YoutubeQuery() {
	flag.Parse()

	client := &http.Client{
		Transport: &transport.APIKey{Key: "DUMMY_KEY"},
	}

	service, err := youtube.New(client)
	if err != nil {
		log.Fatalf("Error creating new YouTube client: %v", err)
	}

	// Make the API call to YouTube.
	var part []string
	call := service.Search.List(part).ChannelId("UCbijK1E1aI7b_GMOBvNDKcQ").Order("date")
	response, err := call.Do()
	if err != nil {
		fmt.Println(err)
	}

	// Group video, channel, and playlist results in separate lists.
	videos := make(map[string]string)

	fmt.Println("response:")
	fmt.Println(response)

	printIDs("Videos", videos)
	//printIDs("Channels", channels)
	//printIDs("Playlists", playlists)
}

// Print the ID and title of each result in a list as well as a name that
// identifies the list. For example, print the word section name "Videos"
// above a list of video search results, followed by the video ID and title
// of each matching video.
// Retrieve resource for the authenticated user's channel

// just for trying youtube API before, not using at the end
func printIDs(sectionName string, matches map[string]string) {
	fmt.Printf("%v:\n", sectionName)
	for id, title := range matches {
		fmt.Printf("[%v] %v\n", "https://www.youtube.com/watch?v="+id, title)
	}
	fmt.Printf("\n\n")
}

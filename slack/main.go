package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/slack-go/slack"
)

type config struct {
	Token     string `json:"token"`
	ChannelID string `json:"channelID"`
}

// slack送信サンプル
func main() {
	config, err := getConfig()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		return
	}

	fmt.Printf("Token: %s\n", config.Token)
	fmt.Printf("Channel: %s\n", config.ChannelID)

	message, err := readMessage()
	if err != nil {
		fmt.Printf("Error reading message: %v\n", err)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	err = sendToSlack(config, message, ctx)

	fmt.Println("Message sent to Slack successfully!")
}

func readMessage() (string, error) {
	fmt.Print("Enter a message to send to Slack: ")
	var message string
	_, err := fmt.Scanln(&message)
	if err != nil {
		return "", err
	}
	return message, nil
}

func getConfig() (*config, error) {
	jsonFile, err := os.Open("config.json")
	if err != nil {
		return nil, err
	}
	defer jsonFile.Close()

	jsonData, err := io.ReadAll(jsonFile)
	if err != nil {
		return nil, err
	}

	var config config
	err = json.Unmarshal(jsonData, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func sendToSlack(config *config, message string, ctx context.Context) error {

	api := slack.New(config.Token)
	channelID, timestamp, err := api.PostMessageContext(ctx, config.ChannelID, slack.MsgOptionText(message, false))
	if err != nil {
		return err
	}
	fmt.Printf("Message sent to channel %s at %s\n", channelID, timestamp)

	return nil
}

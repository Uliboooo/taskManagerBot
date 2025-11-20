package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	"github.com/bwmarrin/discordgo"
	"github.com/joho/godotenv"
)

const PrefixWord = "!"

type SessionManager interface {
	InitializeSession(token string) *discordgo.Session
}

type DiscordSessionManager struct{}

func getToken() (string, error) {
	err := godotenv.Load()
	if err != nil {
		return "", err
	}
	s := os.Getenv("DISCORD_TOKEN")
	return ("Bot " + s), nil
}

func (d *DiscordSessionManager) InitializeSession(token string) *discordgo.Session {
	dg, err := discordgo.New("Bot " + token)
	if err != nil {
		log.Fatalf("Failed to create discord session: %v", err)
	}
	return dg
}

func messageCreate(s *discordgo.Session, m *discordgo.MessageCreate) {
	if m.Author.ID == s.State.User.ID {
		return
	}

	// check msg have PrefixWord
	if !strings.HasPrefix(m.Content, PrefixWord) {
		return
	}

	content := strings.TrimPrefix(m.Content, PrefixWord)
	parts := strings.Fields(content)
	if len(parts) == 0 {
		return
	}

	cmd := parts[0]
	args := parts[1:]

	var resp string
	switch cmd {
	case "ping":
		count := 1
		if len(args) > 0 {
			i, err := strconv.Atoi(args[0])
			if err == nil {
				count = int(i)
			}
		}
		for range count {
			resp += "Pong!\n"
		}
	default:
		return
	}

	_, err := s.ChannelMessageSend(m.ChannelID, resp)
	if err != nil {
		fmt.Printf("sending error: %v\n", err)
	}
}

func main() {
	// geneToken := "Bot " + BotToken
	// fmt.Printf("gened Token: %s\n", geneToken)
	BotToken, err := getToken()
	if err != nil {
		fmt.Printf("Failed to get token: %v\n", err)
	}

	dg, err := discordgo.New(BotToken)
	if err != nil {
		fmt.Printf("faield to create a new discord session: %v\n", err)
		return
	}

	dg.AddHandler(messageCreate)

	dg.Identify.Intents = discordgo.IntentGuildMessages | discordgo.IntentMessageContent

	err = dg.Open()
	if err != nil {
		fmt.Printf("connection error: %v\n", err)
		return
	}

	fmt.Printf("running bot.\n")

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc
	dg.Close()
}

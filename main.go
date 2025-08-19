package main

import (
	"StinkyTommyBot/command"
	"StinkyTommyBot/util"
	"log"
	"os"

	"github.com/bwmarrin/discordgo"
)

var (
	DiscordAuthToken string = os.Getenv("DISCORD_AUTHENTICATION_TOKEN")
)

func main() {
	session, err := discordgo.New("Bot " + DiscordAuthToken)
	if err != nil {
		log.Fatalf("failed to create session: %s", err)
	}

	session.AddHandler(func(s *discordgo.Session, r *discordgo.Ready) {
		log.Printf("Logged in as user %s", r.User.String())
		for _, g := range r.Guilds {
			_, err := s.ApplicationCommandBulkOverwrite(r.Application.ID, g.ID, command.GetAllApplicationCommands())
			if err != nil {
				log.Printf("failed to update commands for guild: %s", g.Name)
				log.Printf("Error updating commands: %s", err)
			} else {
				log.Printf("updated commands for guild: %s", g.Name)
			}
		}
	})

	session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		if i.Type == discordgo.InteractionApplicationCommand {
			HandleCommand(s, i)
		}
	})

	err = session.Open()
	if err != nil {
		log.Fatalf("failed to open session: %s", err)
	}

	util.WaitForCloseSignal()

	err = session.Close()
	if err != nil {
		log.Fatalf("failed to close session: %s", err)
	}
}

func HandleCommand(s *discordgo.Session, i *discordgo.InteractionCreate) {
	command.RegisteredCommands[i.ApplicationCommandData().Name].Handler(s, i)
}

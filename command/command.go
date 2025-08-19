package command

import (
	"github.com/bwmarrin/discordgo"
)

type Definition struct {
	Command *discordgo.ApplicationCommand
	Handler func(s *discordgo.Session, i *discordgo.InteractionCreate)
}

var RegisteredCommands = map[string]Definition{
	GetCommandDefinitionWiki().Command.Name: GetCommandDefinitionWiki(),
}

func GetAllApplicationCommands() []*discordgo.ApplicationCommand {
	commands := make([]*discordgo.ApplicationCommand, 0)
	for _, c := range RegisteredCommands {
		commands = append(commands, c.Command)
	}

	return commands
}

type OptionMap = map[string]*discordgo.ApplicationCommandInteractionDataOption

func ParseOptions(options []*discordgo.ApplicationCommandInteractionDataOption) (om OptionMap) {
	om = make(OptionMap)
	for _, opt := range options {
		om[opt.Name] = opt
	}
	return
}

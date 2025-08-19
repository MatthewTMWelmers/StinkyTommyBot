package command

import (
	"fmt"
	"log"
	"net/http"

	"github.com/bwmarrin/discordgo"
)

func GetCommandDefinitionWiki() Definition {
	return Definition{
		Command: wiki,
		Handler: handler,
	}
}

var wiki = &discordgo.ApplicationCommand{
	Name:        "wiki",
	Description: "Search the RS3 wiki",
	Options: []*discordgo.ApplicationCommandOption{
		{
			Name:        "query",
			Description: "The term to search for",
			Type:        discordgo.ApplicationCommandOptionString,
			Required:    true,
		},
	},
}

func handler(s *discordgo.Session, i *discordgo.InteractionCreate) {
	optionMap := ParseOptions(i.ApplicationCommandData().Options)
	toSearch := optionMap["query"].StringValue()

	req, _ := http.NewRequest("GET", "https://runescape.wiki/", nil)
	query := req.URL.Query()
	query.Add("search", toSearch)
	query.Add("title", "Special:Search")
	query.Add("go", "Go")
	req.URL.RawQuery = query.Encode()

	resp, err := (&http.Client{}).Do(req)
	if err != nil {
		log.Fatalf("failed to complete http lookup: %s", err)
	}

	var responseMessage string
	if resp.Request.URL.Path == "/" {
		responseMessage = fmt.Sprintf("Failed to find page for query: %s", toSearch)
	} else {
		responseMessage = resp.Request.URL.String()
	}

	err = s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: responseMessage,
		},
	})

	if err != nil {
		log.Fatalf("failed to respond to interaction: %s", err)
	}
}

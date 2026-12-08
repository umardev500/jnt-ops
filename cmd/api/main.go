package main

import (
	"os"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

func init() {
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stderr})
}

func main() {
	if err := run(); err != nil {
		log.Fatal().Err(err).Msg("Application stopped with an error")
	}
}

func run() error {
	application, err := InitializeApp()
	if err != nil {
		return err
	}

	defer func() {
		if err := application.Close(); err != nil {
			log.Error().Err(err).Msg("Failed to close application")
		}
	}()

	log.Info().Msg("Starting application...")

	if err := application.Start(); err != nil {
		return err
	}
	return nil
}

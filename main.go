package main

import (
	"fmt"
	"log"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string `mapstructure:"name"`
		Port int `mapstructure:"port"`
	}

	DB struct {
		Host string `mapstructure:"host"`
		User string `mapstructure:"user"`
		Pass string `mapstructure:"pass"`
	}
}

type Secrets struct {

}


func main() {
	viper.SetConfigFile(".env")
	viper.ReadInConfig()
	fmt.Println(viper.Get("PORT"))

	viper.AddConfigPath("./configs")
	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.ReadInConfig()

	port := viper.Get("prod.port")

	fmt.Println(port)

	viper.WatchConfig()

	viper.OnConfigChange(func(e fsnotify.Event) {
		fmt.Println("Config file change:", e.Name)
	})


	command := &cobra.Command{
		Run: func(cmd *cobra.Command, args[]string) {
			fmt.Println(viper.GetString("Flag"))
		},
	}

	viper.SetDefault("Flag", "Flag Value")
	if err := command.Execute(); err != nil {
		log.Fatalln(err)
	}
}
package main

import (
	"fmt"
	"log"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	App struct {
		Name string `mapstructure:"name"`
		Port int `mapstructure:"port"`
	} `mapstructure:"app"`

	DB struct {
		Host string `mapstructure:"host"`
		User string `mapstructure:"user"`
		Pass string `mapstructure:"pass"`
	} `mapstructure:"db"`

	Stripe struct {
		APIKey string `mapstructure:"api_key"`
	} `mapstructure:"stripe"`
}

func main() {
	// viper.SetConfigFile(".env")
	// viper.ReadInConfig()
	// fmt.Println(viper.Get("PORT"))

	// viper.AddConfigPath("./configs")
	// viper.SetConfigName("config")
	// viper.SetConfigType("json")
	// viper.ReadInConfig()

	// port := viper.Get("prod.port")

	// fmt.Println(port)

	// viper.WatchConfig()

	// viper.OnConfigChange(func(e fsnotify.Event) {
	// 	fmt.Println("Config file change:", e.Name)
	// })


	// command := &cobra.Command{
	// 	Run: func(cmd *cobra.Command, args[]string) {
	// 		fmt.Println(viper.GetString("Flag"))
	// 	},
	// }

	// viper.SetDefault("Flag", "Flag Value")
	// if err := command.Execute(); err != nil {
	// 	log.Fatalln(err)
	// }

	if err := godotenv.Load(); err != nil {
		log.Fatalln(err)
	}


	v := viper.New()

	v.SetConfigType("yaml")
	v.SetConfigFile("config.yaml")

	if err := v.ReadInConfig(); err != nil {
		log.Fatalln(err)
	}

	_ = v.BindEnv("stripe.api_key", "STRIPE_API_KEY")
	_ = v.BindEnv("db.host", "DB_HOST")
	_ = v.BindEnv("db.user", "DB_USER")
	_ = v.BindEnv("db.pass", "DB_PASS")

	var config Config

	if err := v.Unmarshal(&config); err != nil {
		log.Fatalln(err)
	}

	fmt.Printf("%+v\n", config)
	
}
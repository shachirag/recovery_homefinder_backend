package main

import "recovery_homefinder_backend/app"

// @title Recovery Homefinder
// @version 0.0.1
// @description Recovery Homefinder Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host tcve5ruqgn.us-east-1.awsapprunner.com
// @BasePath /
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}

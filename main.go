package main

import "recovery_homefinder_backend/app"

// @title Recovery Homefinder
// @version 0.0.1
// @description Recovery Homefinder Backend (in GoLang)
// @contact.name Chirag Sharma
// @license.name MIT
// @host zn2j5663-5052.inc1.devtunnels.ms
// @BasePath /
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}

// @host tcve5ruqgn.us-east-1.awsapprunner.com
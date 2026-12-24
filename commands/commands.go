package commands

import laravel "go.laravel.com"

var All = []laravel.Command{
	&Inspire{},
	// @chisel-install-features
	&InstallFeatures{},
	// @end-chisel-install-features
}

package main

func main() {
	go listen(":2222", "tcp", SSH_BANNER, sshHandler)
	go listen(":2323", "tcp", TELNET_BANNER, telnetHandler)
	select {}
}

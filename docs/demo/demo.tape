# demo.tape records the README GIF with VHS (https://github.com/charmbracelet/vhs) against the demo
# accounts in Moto. Run it from the repository root after seed.sh: vhs docs/demo/demo.tape
Output docs/demo/demo.gif

Set Shell "bash"
Set FontSize 14
Set Width 1600
Set Height 900
Set Padding 20
Set TypingSpeed 35ms
Set Theme "Catppuccin Mocha"

Hide
Type "go build -o docs/demo/bin/awss . && export PATH=$PWD/docs/demo/bin:$PATH && source docs/demo/env.sh && clear"
Enter
Sleep 3s
Show

Type "# Every instance of three accounts in two regions, searched in parallel"
Enter
Type "awss ec2 --all --profiles all --regions all"
Sleep 500ms
Enter
Sleep 5s

Type "clear"
Enter
Type "# Who has the IP 10.20.1.5, in any account and region?"
Enter
Type "awss eni --private-ips 10.20.1.5 --profiles all --regions all"
Sleep 500ms
Enter
Sleep 5s

Type "clear"
Enter
Type "# Every PostgreSQL 13 database, everywhere"
Enter
Type "awss rds --engines postgres --engine-versions '13*' --profiles all --regions all"
Sleep 500ms
Enter
Sleep 4s

Type "clear"
Enter
Type "# JSON for jq: the name and IP of every prod instance"
Enter
Type "awss ec2 --all --profiles prod --regions all --output json | jq -r '.data[] | [.name, .private_ip] | @tsv' | column -t"
Sleep 500ms
Enter
Sleep 5s

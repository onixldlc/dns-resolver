# dns resolver
this is a simple project that i use to learn the basic and fundamental of a dns request

### build
to build the project just do
```
go build -o resolver ./
```

### usage
first before sending anything, create a base64 message first
```
./resolver --build --domain adg.onixldlc.my.id --id 1
```

this should give you something like this `JBoBAAABAAAAAAAAA3d3dwZnb29nbGUDY29tAAABAAE=`

then afterwards add that base64 into the --msg flag like so

```
./resolver --host 8.8.8.8:53 --msg "JBoBAAABAAAAAAAAA3d3dwZnb29nbGUDY29tAAABAAE="
```

### NOTE:
again, this is a learning app it is very barebone and well not a real app... the only reason you would need this is to check how the packet actually looks like and the structure of it all (since wireshark and other traffic dumper tool also gave you the wrapper of the udp packet, whilst this one is actually clean and only shows you the DNS query and response part)
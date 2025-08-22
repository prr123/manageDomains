# manage domains

programs that manages domains

## DomainsV2

Ths Cli string:  
./DomainsV2 cmd /domain=domstr || /yaml=yamlfile [/dbg]

The cli files only requires a domain or yaml flag for the commands add and del.
The yaml flag points to a yaml file that contains a list of domains to be added, deleted or checked.
The domain flag points to a list of doamin names.  
The user must only supply one flag of either yaml or domains.  

## commands

The following commands are implemented:  
- add
- del
- list




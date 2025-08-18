// addDomains
// author: prr azulsoftware
// date: 14 April 2025
// copyright 2025 prr, azul softwre
//

// program adds directories for new domains in the tree cloud/domains
// expect the env variable CLOUD has been declared
// 
// V1 parse domStr
//
// V2 use parse with cmds
//

package main


import(
	"os"
	"log"
	"fmt"
//	"io"
	"strings"

	"wwwTools/manageDomains/domLib"
 util "github.com/prr123/utility/utilLib"
)

func main() {
	var domList []string

    numarg := len(os.Args)
    flags:=[]string{"dbg", "domain", "yaml"}

    useStr := "cmd /domain=domstr || /yaml=yamlfile [/dbg]"
    helpStr := "program that manages domains"

	if numarg == 1 {
		fmt.Printf("help: %s\n", helpStr)
		fmt.Printf("usage is: %s %s\n", os.Args[0], useStr)
        os.Exit(1)
	}

    if numarg > len(flags) + 2 {
        fmt.Println("too many arguments in cl!")
        fmt.Println("usage: %s %s\n", os.Args[0], useStr)
        os.Exit(1)
    }

    if numarg > 1 && os.Args[1] == "help" {
		switch numarg {
		case  2:
			fmt.Printf("help: %s\n", helpStr)
        	fmt.Printf("usage is: %s %s\n", os.Args[0], useStr)
        	os.Exit(1)

		case 3:
			if os.Args[2] == "cmd" {
	        	fmt.Printf("help: %s\n", helpStr)
    	    	fmt.Printf("valid cmds are: add, del, list\n")
        		os.Exit(1)
			}
		}
    }

    flagMap, err := util.ParseFlagsStart(os.Args, flags, 2)
    if err != nil {log.Fatalf("error -- parsing cli flags: %v\n", err)}

	switch os.Args[1] {
	case "add":
	case "del":
	case "list":
	case "check":

	default:
		log.Fatalf("error -- invalid cmd: %s\n", os.Args[1])
	}

    dbg:= false
    _, ok := flagMap["dbg"]
    if ok {dbg = true}

    domStr := ""
    domval, ok := flagMap["domain"]
    if ok {
        if domval.(string) == "none" {log.Fatalf("error -- no domain provided!\n")}
        domStr = domval.(string)
    }

    yamlStr := ""
    yamlval, ok := flagMap["yaml"]
    if ok {
        if yamlval.(string) == "none" {log.Fatalf("error -- no yaml file provided!\n")}
        yamlStr = yamlval.(string)
    }


	if dbg {
		fmt.Printf("cmd: %s\n", os.Args[1])
		fmt.Printf("****** flags ******\n")
		if len(domStr) > 0 {fmt.Printf(" domain: %s\n", domStr)}
		if len(yamlStr) > 0 {fmt.Printf(" yaml:   %s\n", yamlStr)}
		fmt.Printf("**** end flags ****\n")
	}

	switch os.Args[1] {
	case "add":
		domList, err = domLib.GetDomainList(domStr, yamlStr)
		if err != nil {log.Fatalf("error -- GetDomainList: %v\n", err)}
		if dbg {domLib.PrintDomList(domList)}
		err = domLib.AddDomains(domList)
		if err != nil {log.Fatalf("error -- AddDomains: %v\n", err)}

	case "del":
		domList, err = domLib.GetDomainList(domStr, yamlStr)
		if err != nil {log.Fatalf("error -- GetDomainList: %v\n", err)}
		if dbg {domLib.PrintDomList(domList)}
		err = domLib.DelDomains(domList)
		if err != nil {log.Fatalf("error -- DelDomains: %v\n", err)}


	case "list":
		domList, err = domLib.ListDomains()
		if err != nil {log.Fatalf("error -- CheckCloud: %v\n", err)}
		if dbg {domLib.PrintDomList(domList)}

	case "check":
		err = domLib.CheckCloud()
		if err != nil {log.Fatalf("error -- CheckCloud: %v\n", err)}
		if dbg {log.Printf("info --  CheckCloud ok!\n")}

	default:
		log.Fatalf("error -- invalid cli command: %s\n", os.Args[1])
	}

}

/*
func GetDomainList(domStr, yamlStr string) (domList []string, err error) {
	if len(yamlStr) == 0 && len(domStr) == 0 {
		return domList, fmt.Errorf("error -- neither domain nor yaml filename provided!")
	}
	if len(yamlStr) > 0 && len(domStr) > 0 {
		return domList, fmt.Errorf("error -- both domain and yaml filename provided!")
	}

	if len(domStr) > 0 {
		domList, err = readDomainsCli(domStr)
		if err != nil {return domList, fmt.Errorf("error -- readDomains: %v\n",err)}
	}
	if len(yamlStr) > 0 {
		domList, err = readYamlDomains(yamlStr)
		if err != nil {return domList, fmt.Errorf("error -- readYamlDomains: %v\n",err)}
	}

	return domList, nil
}

func readDomainsCli(domStr string)(domList []string, err error) {

	if len(domStr) == 0 {return domList, fmt.Errorf("no DomStr!")}

	st:=0
	domBSl := []byte(domStr)

	for i:=0; i< len(domBSl); i++ {
		if domBSl[i] == ',' {
			dStr := string(domBSl[st:i])
			dStr = strings.TrimSpace(dStr)
			domList = append(domList, dStr)
			if (i+1) < len(domBSl) {
				st = i+1
			} else { break; }
		}
	}
	dStr := string(domBSl[st:])
	dStr = strings.TrimSpace(dStr)
	if len(dStr) >0 {
		domList = append(domList, dStr)
	}

	return domList, nil
}


func ReadYamlDomains(yamlStr string)(domList []string, err error) {

	if len(yamlStr) == 0 {return domList, fmt.Errorf("no DomStr!")}

	// check for yaml ext

	yamlFilnam := yamlStr + ".yaml"

	domList, err = domLib.ReadDomains(yamlFilnam)
//	yamlBs, err := os.ReadFile(yamlFilnam)
	if err != nil {return domList, fmt.Errorf("yaml file read fail: %v", err)}

//	fmt.Printf("dbg -- yamlFilnam\n%s\n",yamlBs)

	return domList, nil
}
*/

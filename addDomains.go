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

package main


import(
	"os"
	"log"
	"fmt"
	"io"
	"strings"
	"syscall"
 util "github.com/prr123/utility/utilLib"
)

func main() {
	var domList []string

    numarg := len(os.Args)
    flags:=[]string{"dbg", "domains"}

    useStr := " /domains=domstr [/dbg]"
    helpStr := "creates domain directories in cloud/domains\nExpects env variable CLOUD has been defined!\n"

    if numarg > len(flags) +1 {
        fmt.Println("too many arguments in cl!")
        fmt.Println("usage: %s %s\n", os.Args[0], useStr)
        os.Exit(-1)
    }

    if numarg == 1 || (numarg > 1 && os.Args[1] == "help") {
        fmt.Printf("help: %s\n", helpStr)
        fmt.Printf("usage is: %s %s\n", os.Args[0], useStr)
        os.Exit(1)
    }

    flagMap, err := util.ParseFlags(os.Args, flags)
    if err != nil {log.Fatalf("util.ParseFlags: %v\n", err)}


    dbg:= false
    _, ok := flagMap["dbg"]
    if ok {dbg = true}

    domStr := ""
    domval, ok := flagMap["domains"]
    if !ok {
        log.Fatalf("error -- no domain flag!\n")
    } else {
        if domval.(string) == "none" {log.Fatalf("error: no domain provided!\n")}
        domStr = domval.(string)
    }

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

	if dbg {
		fmt.Printf("dbg -- domains: %d\n", len(domList))
		for i:=0; i< len(domList); i++ {
			fmt.Printf("   -:%d: %s\n", i, domList[i])
		}
		setUID := syscall.Getuid()
		fmt.Printf("dbg -- uid: %d\n", setUID)
	}


	top := os.Getenv("CLOUD")
	if top == "" {log.Fatalf("error -- no cloud var found")}
	fmt.Printf("info -- found cloud: %s\n", top)

	_, err = os.Stat(top)
	if err != nil {log.Fatalf("error -- cloud directory does not exist: %v\n", err)}
	fmt.Printf("info -- directory cloud exists!\n")

	// check for dir: domains
	domainsDir := top + "/domains"
	_, err = os.Stat(domainsDir)
	if err != nil {log.Fatalf("error -- cloud/domains directory does not exist: %v\n", err)}
	fmt.Printf("info -- directory cloud/domains exists!\n")

	// check for dir: domains
	baseDir := top + "/domains/base"
	_, err = os.Stat(baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			log.Fatalf("error -- cloud/domains/base directory does not exist: %v\n", err)
		}
		log.Fatalf("error -- checking dir %s: %v\n", baseDir, err)
	}
	fmt.Printf("info -- directory cloud/domains/base exists!\n")

//	ndom := make([]byte,128)

	for idom:=0; idom<len(domList); idom++ {

//		dom := []byte(domList[idom])
/*
		for i:=0; i<len(dom); i++ {
			ndom[i]=dom[i]
			if dom[i] == '.' {ndom[i] = '_'}
		}
*/
//		ndomStr := string(dom[:len(dom)])
		ndomStr := domList[idom]
		fmt.Printf("info %d -- ndomStr: %s\n",idom, ndomStr)

		// check for domain
		domDir, err := creDir(domainsDir, ndomStr)
		if err != nil {log.Fatalf("error -- creating dir for domain %s: %v\n", ndomStr, err)}
		log.Printf("info -- created dir for domain %s\n", ndomStr)

		subHtml, err := creDir(domDir, "html")
		if err != nil {log.Fatalf("error -- creating html: %v\n", err)}
		log.Printf("info -- created subdir : %s\n", subHtml)

		subJs, err := creDir(domDir, "js")
		if err != nil {log.Fatalf("error -- creating js: %v\n", err)}
		log.Printf("info -- created subdir : %s\n", subJs)

		subImg, err := creDir(domDir, "img")
		if err != nil {log.Fatalf("error -- creating img: %v\n", err)}
		log.Printf("info -- created subdir : %s\n", subImg)

		subDevops, err := creDir(domDir, "devops")
		if err != nil {log.Fatalf("error -- creating devops: %v\n", err)}
		log.Printf("info -- created subdir : %s\n", subDevops)

		subBack, err := creDir(domDir, "backup")
		if err != nil {log.Fatalf("error -- creating backup: %v\n", err)}
		log.Printf("info -- created subdir : %s\n", subBack)

		// still need to copy cr and service file from base
		err =copyBaseFiles(ndomStr, subDevops)
		if err != nil {log.Fatalf("error -- copy devops files from base: %v\n", err)}
		log.Printf("info -- copied base files!\nsuccess\n")
	}
	fmt.Printf("info -- created all new domain directories!\n")
}

func creDir(dir, subdir string) (sub string, err error) {
	base := dir + "/" + subdir
	_, err = os.Stat(base)
	if err != nil {
		if os.IsNotExist(err) {
			err1 := os.Mkdir(base, 0750)
			if err1 != nil {return "", fmt.Errorf("could create subdir %s for dir %s: %v\n",subdir, dir, err1)}
			log.Printf("info -- created sub dir\n")
		} else {
			return "", fmt.Errorf("stat error: %v\n", err)
		}
	} else {
		return base, fmt.Errorf("info -- sub dir: %s already exists\n", base)
	}
	return base, nil
}

func copyBaseFiles(ndomStr, devops string)(err error) {

	top := os.Getenv("CLOUD")
	srcFilnam := top + "/domains/base/devops/base.cr"
    srcFile, err := os.Open(srcFilnam)
    if err != nil {return fmt.Errorf("source file: %v", err)}
    defer srcFile.Close()

	destFilnam := devops + "/" + ndomStr + ".cr"
    destFile, err := os.Create(destFilnam) // creates if file doesn't exist
    if err != nil {return fmt.Errorf("dest file: %v", err)}
    defer destFile.Close()

    _, err = io.Copy(destFile, srcFile) // check first var for number of bytes copied
    if err != nil {return fmt.Errorf("copy cr file: %v", err)}


    err = destFile.Sync()
    if err != nil {return fmt.Errorf("file sync: %v", err)}

	nsrcFilnam := top + "/domains/base/devops/base.service"
    nsrcFil, err := os.Open(nsrcFilnam)
    if err != nil {return fmt.Errorf("source file: %v", err)}
    defer nsrcFil.Close()

	ndestFilnam := devops + "/" + ndomStr + ".service"
    ndestFil, err := os.Create(ndestFilnam) // creates if file doesn't exist
    if err != nil {return fmt.Errorf("dest file: %v", err)}
    defer ndestFil.Close()

    _, err = io.Copy(ndestFil, nsrcFil) // check first var for number of bytes copied
    if err != nil {return fmt.Errorf("copy service file: %v", err)}

    err = ndestFil.Sync()
    if err != nil {return fmt.Errorf("file sync: %v", err)}

	return nil
}

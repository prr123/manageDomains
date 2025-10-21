// addDomain
// author: prr azulsoftware
// date: 14 April 2025
// copyright 2025 prr, azul softwre
//

// program adds a directory for a new domain in the tree cloud/domains
// expect the env variable CLOUD has been declared
//
// 21/20/2025
//  - add backup sub dir
//  - fix domain in cr file


package main


import(
	"os"
	"log"
	"fmt"
	"io"
	"bytes"
//	"strings"
	"syscall"
 util "github.com/prr123/utility/utilLib"
)

func main() {

    numarg := len(os.Args)
    flags:=[]string{"dbg", "domain"}

    useStr := " /domain=domstr [/dbg]"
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
    domval, ok := flagMap["domain"]
    if !ok {
        log.Fatalf("error -- no domain flag!\n")
    } else {
        if domval.(string) == "none" {log.Fatalf("error: no domain provided!\n")}
        domStr = domval.(string)
    }


	if dbg {
		fmt.Printf("dbg -- domain: %s\n", domStr)
		setUID := syscall.Getuid()
		fmt.Printf("dbg -- uid: %d\n", setUID)
	}

	ndom := make([]byte,128)
	dom := []byte(domStr)
	for i:=0; i<len(domStr); i++ {
		ndom[i]=dom[i]
		if dom[i] == '.' {ndom[i] = '_'}
	}
	ndomStr := string(ndom[:len(domStr)])
	fmt.Printf("info -- ndomStr: %s\n", ndomStr)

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

	// check for domain
	domDir, err := creDir(domainsDir, domStr)
	if err != nil {log.Fatalf("error -- creating dir for domain %s: %v\n", domStr, err)}
	log.Printf("info -- created dir for domain %s\n", domStr)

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

	subBackup, err := creDir(domDir, "backup")
	if err != nil {log.Fatalf("error -- creating backup: %v\n", err)}
	log.Printf("info -- created subdir : %s\n", subBackup)

	// still need to copy cr and service file from base
	err =copyBaseFiles(ndomStr, subDevops)
	if err != nil {log.Fatalf("error -- copy devops files from base: %v\n", err)}
	log.Printf("info -- copied base files!\n")

	// need to edit cr file
	err = editCrFile(domDir, ndomStr)
	if err != nil {log.Fatalf("error -- editCrFile: %v\n", err)}
	log.Printf("info -- edited cr file!\nsuccess\n")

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

func editCrFile(domDir, ndomStr string)(err error) {

	dbg:= false

	crFilnam := domDir +"/devops/" + ndomStr + ".cr"
	crInp, err := os.ReadFile(crFilnam)
	if err != nil {return fmt.Errorf("read: %v", err)}
//	if dbg {fmt.Printf("*****\n%s\n******\n", crInp)}

	idx := bytes.Index(crInp, []byte("- Domain: "))
	if idx == -1 {return fmt.Errorf("cannot find Domain in cr file!")}

//	if dbg {fmt.Printf("idx: %d\n", idx)}

	idx2 := bytes.IndexByte(crInp[idx:], '\n')
//	if dbg {fmt.Printf("idx2: %d\n", idx2)}

	crOut := bytes.Clone(crInp[:idx+10])
	dom := []byte(ndomStr)
	for i:=0; i< len(ndomStr); i++ {
		if dom[i] == '_' {dom[i] = '.'}
	}
//	if dbg {fmt.Printf("dom: %s\n", dom)}
//	if dbg {fmt.Printf("crOut: %s\n", crOut)}

	crOut = append(crOut, dom...)
	crOut = append(crOut, '\n')
//	if dbg {fmt.Printf("crOut2:\n%s\n", crOut)}

	crOut = append(crOut, crInp[idx+idx2 +1:]...)
	if dbg {fmt.Printf("crOut:\n%s\n", crOut)}

	err = os.WriteFile(crFilnam, crOut, 0666)
	if err != nil {return fmt.Errorf("write: %v", err)}

	return nil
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

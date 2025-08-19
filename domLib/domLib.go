// domLib
//

package domLib

import (
	"fmt"
	"os"
	"time"
	"strings"
	"crypto/tls"
	"errors"

	"github.com/goccy/go-yaml"
)

type domlist struct {
	DomList []string `yaml:"domains"`
}

func ReadDomainsTest(yamlFilnam string) (domList []string, err error) {

	cloudDir := os.Getenv("Cloud")
	if cloudDir == "" {return domList, fmt.Errorf("Cloud not defined!")}

	homeDir := os.Getenv("HOME")
	if homeDir == "" {return domList, fmt.Errorf("HOME not defined!")}

	fullYamlFilnam := homeDir + "/go/src/wwwTools/manageDomains/yaml/" + yamlFilnam


	domSlice, err := os.ReadFile(fullYamlFilnam)
	if err != nil {return domList, fmt.Errorf("cannot read yaml file: %v", err)}
	if len(domSlice) == 0 {return domList, fmt.Errorf("no content in yaml file!")}

	var dList domlist

	err = yaml.Unmarshal(domSlice, &dList)
	if err != nil {return domList, fmt.Errorf("cannot unmarshal yaml file: %v", err)}

	fmt.Printf("domains: %d\n", len(dList.DomList))

	return dList.DomList, nil
}

func ReadDomains(yamlFilnam string) (domList []string, err error) {

	cloudDir := os.Getenv("Cloud")
	if cloudDir == "" {return domList, fmt.Errorf("Cloud not defined!")}

	fullYamlFilnam := cloudDir + "/yaml/" + yamlFilnam

	domSlice, err := os.ReadFile(fullYamlFilnam)
	if err != nil {return domList, fmt.Errorf("cannot read yaml file: %v", err)}
	if len(domSlice) == 0 {return domList, fmt.Errorf("no content in yaml file!")}

	var dList domlist

	err = yaml.Unmarshal(domSlice, &dList)
	if err != nil {return domList, fmt.Errorf("cannot unmarshal yaml file: %v", err)}

	fmt.Printf("domains: %d\n", len(dList.DomList))

	return dList.DomList, nil
}

func GetDomainList(domStr, yamlStr string) (domList []string, err error) {
    if len(yamlStr) == 0 && len(domStr) == 0 {
        return domList, fmt.Errorf("error -- neither domain nor yaml filename provided!")
    }
    if len(yamlStr) > 0 && len(domStr) > 0 {
        return domList, fmt.Errorf("error -- both domain and yaml filename provided!")
    }

    if len(domStr) > 0 {
        domList, err = ReadDomainsCli(domStr)
        if err != nil {return domList, fmt.Errorf("error -- readDomains: %v\n",err)}
    }
    if len(yamlStr) > 0 {
        domList, err = ReadYamlDomains(yamlStr)
        if err != nil {return domList, fmt.Errorf("error -- readYamlDomains: %v\n",err)}
    }

    return domList, nil
}

func ReadDomainsCli(domStr string)(domList []string, err error) {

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

    domList, err = ReadDomains(yamlFilnam)

    if err != nil {return domList, fmt.Errorf("yaml file read fail: %v", err)}

    return domList, nil
}




func ListDomains() (domList []string, err error) {

	cloudDir := os.Getenv("Cloud")
	if cloudDir == "" {return domList, fmt.Errorf("Cloud not defined!")}

	dirEntry, err := os.ReadDir(cloudDir + "/domains")
	if err != nil {return domList, fmt.Errorf("cannot read cloud domains: %v", err)}
	if len(dirEntry) == 0 {return domList, fmt.Errorf("no domain entries found!")}

	baseDir := false
	devDir := false
	for _, entry := range dirEntry {
		if !entry.IsDir() {continue}
		if entry.Name() == "base" {baseDir = true; continue;}
		if entry.Name() == "develop" {devDir = true; continue;}

		domList = append(domList, entry.Name())
	}
	if !baseDir {return domList, fmt.Errorf("no base domain found!")}
	if !devDir {return domList, fmt.Errorf("no develop domain found!")}
	return domList, nil
}

// generate a yaml file listing all dir form the dir cloud/domains except base and develop
func GenYamlDirList(filnam string) (err error) {

	cloudDir := os.Getenv("Cloud")
	if cloudDir == "" {return fmt.Errorf("Cloud not defined!")}

	yamlDir := cloudDir + "/yaml"
	info, err := os.Stat(yamlDir)
	if err != nil {return fmt.Errorf("yamlDir: %v!", err)}
	if !info.IsDir() {return fmt.Errorf("no yamlDir: %s!", yamlDir)}

	yamlFilnam := yamlDir + "/" + filnam
	yamlFil, err := os.Create(yamlFilnam)
	if err != nil {return fmt.Errorf("cannot create yaml File: %v!", err)}
	defer yamlFil.Close()

	_, err = yamlFil.WriteString("---\ndomains:\n")
	if err != nil {return fmt.Errorf("cannot write to yaml File: %v!", err)}

	domList, err := ListDomains()
	if err != nil {return fmt.Errorf("ListDomains error: %v!", err)}

	for i:=0; i< len(domList); i++ {
		_, err = yamlFil.WriteString(" - " + domList[i] + "\n")
		if err != nil {return fmt.Errorf("cannot write to yaml File: %v!", err)}
	}

	return nil
}

func CheckCloud() (err error) {
    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

    _, err = os.Stat(rootCloud)
    if err != nil {return fmt.Errorf("cloud directory does not exist: %v\n", err)}

	// need to check for yaml

    // check for dir: domains
    domainsDir := rootCloud + "/domains"
    _, err = os.Stat(domainsDir)
    if err != nil {return fmt.Errorf("domains subdirectory: %v\n", err)}

    yamlDir := rootCloud + "/yaml"
    _, err = os.Stat(yamlDir)
    if err != nil {return fmt.Errorf("yaml subdirectory: %v\n", err)}

    // check for dir: domains
    baseDir := rootCloud + "/domains/base"
    _, err = os.Stat(baseDir)
    if err != nil {
        if os.IsNotExist(err) {
            return fmt.Errorf("cloud/domains/base directory does not exist: %v\n", err)
        }
        return fmt.Errorf("base dir %s: %v\n", baseDir, err)
    }

	return nil
}

func CheckDomain(domain string) (err error) {

    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

    domDir := rootCloud + "/domains/" + domain
    _, err = os.Stat(domDir)
    if err != nil {return fmt.Errorf("domain subdirectory: %v\n", err)}

	jsDir := domDir + "/js"
    _, err = os.Stat(jsDir)
    if err != nil {return fmt.Errorf("domain subdirectory js: %v\n", err)}

	htmlDir := domDir + "/html"
    _, err = os.Stat(htmlDir)
    if err != nil {return fmt.Errorf("domain subdirectory html: %v\n", err)}

	imgDir := domDir + "/img"
    _, err = os.Stat(imgDir)
    if err != nil {return fmt.Errorf("domain subdirectory img: %v\n", err)}

	devopDir := domDir + "/devops"
    _, err = os.Stat(devopDir)
    if err != nil {return fmt.Errorf("domain subdirectory devops: %v\n", err)}

	return nil
}

func CheckDomainExt(domain string) (errList []string, err error) {

	var errJs, errHtml, errImg, errDev error
    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" {
		return errList, fmt.Errorf("env var 'cloud' not found found!")
	}

    domDir := rootCloud + "/domains/" + domain
    _, err = os.Stat(domDir)
    if err != nil {return errList, fmt.Errorf("domain subdirectory: %v\n", err)}

	jsDir := domDir + "/js"
    _, err1 := os.Stat(jsDir)
    if err1 != nil {
		errJs = fmt.Errorf("domain subdirectory js: %v\n", err1)
		errList = append(errList, errJs.Error())
	}

	htmlDir := domDir + "/html"
    _, err1 = os.Stat(htmlDir)
    if err1 != nil {
		errHtml = fmt.Errorf("domain subdirectory html: %v\n", err1)
		errList = append(errList, errHtml.Error())
	}

	imgDir := domDir + "/img"
    _, err1 = os.Stat(imgDir)
    if err1 != nil {
		errImg = fmt.Errorf("domain subdirectory img: %v\n", err1)
		errList = append(errList, errImg.Error())
	}

	devopDir := domDir + "/devops"
    _, err1 = os.Stat(devopDir)
    if err1 != nil {
		errDev = fmt.Errorf("domain subdirectory devops: %v\n", err1)
		errList = append(errList, errDev.Error())
	}

	err = errors.Join(errJs, errHtml, errImg, errDev)

//	fmt.Printf("error: %v", err)
	return errList, err
}



func AddDomain (domain string) (err error) {

    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

    domDir := rootCloud + "/domains/" + domain
    _, err = os.Stat(domDir)
    if err == nil {
		return fmt.Errorf("domain subdirectory exists!\n")
	} else {
        if !(os.IsNotExist(err)) {
            return fmt.Errorf("domain subdir general err: %v\n", err)
        }
    }

	err = os.Mkdir(domDir, 0750)
    if err != nil {return fmt.Errorf("domain subdirectory creation: %v!\n", err)}

	jsDir := domDir + "/js"
	err = os.Mkdir(jsDir, 0750)
    if err != nil {return fmt.Errorf("domain subdirectory js creation: %v!\n", err)}

	htmlDir := domDir + "/html"
	err = os.Mkdir(htmlDir, 0750)
    if err != nil {return fmt.Errorf("domain subdirectory html creation: %v!\n", err)}

	imgDir := domDir + "/img"
	err = os.Mkdir(imgDir, 0750)
    if err != nil {return fmt.Errorf("domain subdirectory img creation: %v!\n", err)}

	devopDir := domDir + "/devops"
	err = os.Mkdir(devopDir, 0750)
    if err != nil {return fmt.Errorf("domain subdirectory devops creation: %v!\n", err)}

	return nil
}

func AddDomains (domList []string) (err error) {

	for i:=0; i<len(domList); i++ {
		err = AddDomain(domList[i])
		if err != nil {return fmt.Errorf("AddDomain %s: %v", domList[i], err)}
		err = CreCr(domList[i])
		if err != nil {return fmt.Errorf("AddDomain CreCr %s: %v", domList[i], err)}
		err = CreLink(domList[i])
		if err != nil {return fmt.Errorf("AddDomain CreLink %s: %v", domList[i], err)}
	}

	return nil
}

func DelDomain (domain string) (err error) {

    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

    domDir := rootCloud + "/domains/" + domain
    _, err = os.Stat(domDir)
    if err != nil {
        if os.IsNotExist(err) {
            return nil
        } else {
            return fmt.Errorf("domain subdir general err: %v\n", err)
		}
    }

	err = os.RemoveAll(domDir)
	if err != nil {return fmt.Errorf("remove: %v", err)}

	return nil
}

func DelDomains (domList []string) (err error) {

	for i:=0; i<len(domList); i++ {
		err = DelDomain(domList[i])
		if err != nil {return fmt.Errorf("DelDomain %s: %v", domList[i], err)}
	}

	return nil
}


func CheckDomains (domList []string) (err error) {

//	checkErr := false
	for i:=0; i<len(domList); i++ {
		err = CheckDomain(domList[i])
		if err != nil {return fmt.Errorf("checkDomain %s: %v", domList[i], err)}
	}
	return nil
}

func PrintDomList (domList []string) {

	fmt.Printf("***** domains %d *****\n",len(domList))
	for i:=0; i< len(domList); i++ {
		fmt.Printf(" --%d: %s\n",i+1, domList[i])
	}
	fmt.Printf("**** end domains *****\n")

}

func CreCr (domain string)(err error) {

    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

	domAlt := []byte(domain)
	for i:=0; i<len(domAlt); i++ {
		if domAlt[i] == '.' {domAlt[i] = '_'}
	}

    crFilnam := rootCloud + "/domains/" + domain + "/devops/" + string(domAlt) + ".cr"
    _, err = os.Stat(crFilnam)
    if err == nil {
		return fmt.Errorf("domain cr file %s exists!\n", crFilnam)
	} else {
        if !(os.IsNotExist(err)) {
            return fmt.Errorf("domain cr file err: %v\n", err)
        }
    }

	crFil, err := os.Create(crFilnam)
	if err != nil {return fmt.Errorf("cannot create cr yaml File: %v!", err)}
	defer crFil.Close()

	_, err = crFil.WriteString("---\nAccount: azul\nDomains:\n")
	if err != nil {return fmt.Errorf("cannot write to cr yaml File: %v!", err)}

	Str := fmt.Sprintf("- Domain: %s\n", domain)
	_, err = crFil.WriteString(Str)
	if err != nil {return fmt.Errorf("cannot write to cr yaml File: %v!", err)}

	_, err = crFil.WriteString("  Email: admin@imgerp.eu\n")
	if err != nil {return fmt.Errorf("cannot write to cr yaml File: %v!", err)}

	Str = fmt.Sprintf("  Start: %s\n",time.Now().Format("02/01/2006")) 
	_, err = crFil.WriteString(Str)
	if err != nil {return fmt.Errorf("cannot write to cr yaml File: %v!", err)}

	_, err = crFil.WriteString("  Country: ES\n  Province: Valencia\n  Locality: Valencia\n  Organisation: azul software\n  OrganisationUnit: admin\n")
	if err != nil {return fmt.Errorf("cannot write to cr yaml File: %v!", err)}

	// service file

    svFilnam := rootCloud + "/domains/" + domain + "/devops/" + string(domAlt) + ".service"
    _, err = os.Stat(svFilnam)
    if err == nil {
		return fmt.Errorf("domain service file %s exists!\n", svFilnam)
	} else {
        if !(os.IsNotExist(err)) {
            return fmt.Errorf("domain service file err: %v\n", err)
        }
    }

	svFil, err := os.Create(svFilnam)
	if err != nil {return fmt.Errorf("cannot create service File: %v!", err)}
	defer svFil.Close()

	_, err = svFil.WriteString("[Unit]\nDescription=https fastserver\nAfter=network.target\n\n[Service]\n")
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	Str=fmt.Sprintf("ExecStart=/home/peter/go/src/service/http/fasthttps/fastHttpsMapV5 /domain=%s /port=9001 /index=indexBase /dbg\n", domain)
	_, err = svFil.WriteString(Str)
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	Str=fmt.Sprintf("WorkingDirectory=/home/peter/go/src/service/http/fasthttps\n")
	_, err = svFil.WriteString(Str)
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	_, err = svFil.WriteString("User=webadmin\nGroup=webadmin\nRestart=always\nRestartSec=3\n\n")
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	_, err = svFil.WriteString("CapabilityBoundingSet=CAP_NET_BIND_SERVICE\nAmbientCapabilities=CAP_NET_BIND_SERVICE\n\n")
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	_, err = svFil.WriteString("[Install]\nWantedBy=multi-user.target\n")
	if err != nil {return fmt.Errorf("cannot write to service File: %v!", err)}

	return nil
}

func ReadCr (domain string)(err error) {

	return nil
}

func CreLink (domain string)(err error) {

    rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return fmt.Errorf("env var 'cloud' not found found!")}

	lib := rootCloud + "/domains/base/js/azulNLibV14.js"
	_, err = os.Stat(lib)
	if err != nil {return fmt.Errorf("azul lib fail: %v", err)}

	tgtDir := rootCloud + "/domains/" + domain + "/js"
	tgt := rootCloud + "/domains/" + domain + "/js/azulNLibV14.js"
	_, err = os.Stat(tgtDir)
	if err != nil {return fmt.Errorf("tgtDir fail: %v", err)}

	err = os.Symlink(lib, tgt)
//	err = os.Link(lib, tgt)
	if err != nil {return fmt.Errorf("link fail: %v", err)}

	return nil
}

func GetTlsCert(domain string) (cert tls.Certificate, err error) {

	rootCloud := os.Getenv("CLOUD")
    if rootCloud == "" { return cert, fmt.Errorf("env var 'cloud' not found found!")}

	domAlt := []byte(domain)
	for i:=0; i<len(domAlt); i++ {
		if domAlt[i] == '.' {domAlt[i] = '_'}
	}

    keyFilnam := rootCloud + "/domains/" + domain + "/devops/" + string(domAlt) + ".key"
    certFilnam := rootCloud + "/domains/" + domain + "/devops/" + string(domAlt) + ".crt"

	cert, err = tls.LoadX509KeyPair(certFilnam, keyFilnam)
	if err != nil {return cert, fmt.Errorf("cannot load tls certs for domain %s: %v", domain, err)}

	return cert, nil
}

/*
    _, err = os.Stat(crFilnam)
    if err == nil {
		return fmt.Errorf("domain cr file %s exists!\n", crFilnam)
	} else {
        if !(os.IsNotExist(err)) {
            return fmt.Errorf("domain cr file err: %v\n", err)
        }
    }
*/


func CheckCert(domain string) (certs tls.Certificate, err error) {

    return certs, nil
}

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"github.com/brianvoe/gofakeit/v7"
	"encoding/csv"
	"time"
)

// jobFamilies and jobFunctions have no gofakeit equivalent, so they're hardcoded.
var jobFamilies = []string{
	"Engineering", "Finance", "Human Resources", "Sales", "Marketing",
	"Legal", "Operations", "Information Technology", "Customer Support",
}

var payGrades = []string{
    "G01", "G02", "G03", "G04", "G05", "G06", "G07",
    "G08", "G09", "G10", "G11", "G12", "G13", "G14", "G15",
}

var compZones = []string{"Zone 1", "Zone 2", "Zone 3", "Zone 4"}

var terminationReasons = []string{
    "", "Voluntary", "Involuntary", "Retirement", "Layoff", "End of Contract",
}

var orgLevel1 = []string{"Acme Corporation"}
var orgLevel2 = []string{"North America", "EMEA", "APAC", "LATAM"}
var orgLevel3 = []string{
    "Engineering", "Sales", "Marketing", "Finance",
    "Operations", "Human Resources", "Legal", "IT",
}
var orgLevel4 = []string{
    "Product Engineering", "Platform Engineering", "Field Sales", "Customer Success",
    "Brand Marketing", "Corporate Finance", "Global Operations", "Talent Acquisition",
    "Corporate Legal", "IT Infrastructure",
}

// orgLevel3Children constrains Organization Level 4 to a valid child of the
// row's own Organization Level 3, so "Legal" never pairs with "Field Sales".
var orgLevel3Children = map[string][]string{
    "Engineering":     {"Product Engineering", "Platform Engineering"},
    "Sales":           {"Field Sales", "Customer Success"},
    "Marketing":       {"Brand Marketing"},
    "Finance":         {"Corporate Finance"},
    "Operations":      {"Global Operations"},
    "Human Resources": {"Talent Acquisition"},
    "Legal":           {"Corporate Legal"},
    "IT":              {"IT Infrastructure"},
}
var orgLevel5 = []string{"Pod 1", "Pod 2", "Pod 3", "Pod 4", "Pod 5"}
var orgLevel6 = []string{"Squad 1", "Squad 2", "Squad 3", "Squad 4", "Squad 5"}
var orgLevel7 = []string{"Crew 1", "Crew 2", "Crew 3", "Crew 4", "Crew 5"}
var orgLevel8 = []string{"Cell 1", "Cell 2", "Cell 3", "Cell 4", "Cell 5"}
var orgLevel9 = []string{"Unit 1", "Unit 2", "Unit 3", "Unit 4", "Unit 5"}
var orgLevel10 = []string{"Cost Center 001", "Cost Center 002", "Cost Center 003", "Cost Center 004", "Cost Center 005"}

var jobLevels = []string{
    "IC1", "IC2", "IC3", "IC4", "IC5",
    "M1", "M2", "M3", "D1", "D2",
    "VP", "SVP", "EVP",
}

var raceEthnicities = []string{
    "White", "Black or African American", "Hispanic or Latino", "Asian",
    "American Indian or Alaska Native", "Native Hawaiian or Other Pacific Islander",
    "Two or More Races",
}


var activeStatuses = []string{"Active", "Inactive"}
var rehiredValues = []string{"Yes", "No"}
var payBasisValues = []string{"Hourly", "Salary"}

func randomFrom(faker *gofakeit.Faker, options []string) string {
	if len(options) == 0 {
		return ""
	}
	return options[faker.IntN(len(options))]
}

func skipColumn(c ColumnInfo) bool {
	if c.DataType == "" {
		return true
	}
	return strings.HasPrefix(c.ExcelColumnName, "Custom Field")
}

var jobFunctions = []string{
	"Software Development", "Quality Assurance", "Accounting", "Financial Planning",
	"Recruiting", "Talent Management", "Field Sales", "Account Management",
	"Product Marketing", "Digital Marketing", "Corporate Legal", "Facilities",
	"IT Support", "Customer Support",
}

type ColumnInfo struct {
		DataType string `json:"DataType"`
		Order string `json:"Order"`
		ExcelColumnName string `json:"ExcelColumnName"`
		Format string `json:"Format"`
		IsDate string `json:"IsDate"`
		IsDouble string `json:"IsDouble"`
		IsInteger string `json:"IsInteger"`
	}

func yearsAgo(years int) time.Time {
    return time.Now().AddDate(-years, 0, 0)
}

func generateVal(faker *gofakeit.Faker, col ColumnInfo, rowID int) string {
    if col.IsDate == "1" {
        switch col.ExcelColumnName {
        case "Date of Birth":
            return faker.DateRange(yearsAgo(65), yearsAgo(18)).Format("01/02/2006")
        case "Hire Date", "Seniority Date", "Termination Date":
            return faker.DateRange(yearsAgo(30), time.Now()).Format("01/02/2006")
        case "Current Job Title Start Date", "Current Job Level Start Date":
            return faker.DateRange(yearsAgo(15), time.Now()).Format("01/02/2006")
        default:
            return faker.Date().Format("01/02/2006")
        }
    }
    if col.IsInteger == "1" {
        if col.ExcelColumnName == "Age" {
            return strconv.Itoa(faker.Number(18, 65))
        }
        return strconv.Itoa(faker.Number(0, 100))
    }
    if col.IsDouble == "1" {
        switch col.ExcelColumnName {
        case "Base Rate of Pay (per Hour)":
            return fmt.Sprintf("%.2f", faker.Float64Range(15, 150))
        case "Bonus (Annual Amount)":
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 50000))
        case "Equity Awards (Annual Value)":
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 200000))
        case "Unvested Equity Amount":
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 500000))
        case "Compa-ratio":
            return fmt.Sprintf("%.2f", faker.Float64Range(0.70, 1.30))
        case "TimeInCompany":
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 30))
        case "TimeInPosition", "TimeInLevel":
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 15))
        default:
            return fmt.Sprintf("%.2f", faker.Float64Range(0, 100000))
        }
    }

    switch col.DataType {
    case "String":
       switch col.ExcelColumnName {
        case "Currency Code":
            return faker.CurrencyShort()
        case "Gender":
            g := faker.Gender()
            if g == "" {
                return ""
            }
            return strings.ToUpper(g[:1]) + g[1:]
        case "Job Title":
            return faker.JobTitle()
        case "Job Family":
            return randomFrom(faker, jobFamilies)
        case "Job Function":
            return randomFrom(faker, jobFunctions)
        case "Work Location City":
            return faker.City()
		case "Work Location Name":
    		return faker.City() + " Office"
        case "Work Location State":
            return faker.State()
        case "Work Location Postal Code":
            return faker.Zip()
        case "Work Location Country":
            return faker.Country()
		case "Pay Grade":
    		return randomFrom(faker, payGrades)
		case "Compensation Geographic Zone":
    		return randomFrom(faker, compZones)
		case "Termination Reason":
    		return randomFrom(faker, terminationReasons)
        case "Organization Level 1":
    		return randomFrom(faker, orgLevel1)
		case "Organization Level 2":
    		return randomFrom(faker, orgLevel2)
		case "Organization Level 3":
    		return randomFrom(faker, orgLevel3)
		case "Organization Level 4":
    		return randomFrom(faker, orgLevel4)
		case "Organization Level 5":
    		return randomFrom(faker, orgLevel5)
		case "Organization Level 6":
    		return randomFrom(faker, orgLevel6)
		case "Organization Level 7":
    		return randomFrom(faker, orgLevel7)
		case "Organization Level 8":
    		return randomFrom(faker, orgLevel8)
		case "Organization Level 9":
    		return randomFrom(faker, orgLevel9)
		case "Organization Level 10":
    		return randomFrom(faker, orgLevel10)
		case "Active / Inactive Status":
    		return randomFrom(faker, activeStatuses)
		case "Rehired?":
    		return randomFrom(faker, rehiredValues)
		case "Pay Basis (Hourly / Salary)":
    		return randomFrom(faker, payBasisValues)
		case "Employee ID":
    		return fmt.Sprintf("%08d", rowID+1)
		case "Current Supervisor ID":
    		return faker.Numerify("########")
		case "Job Level":
    		return randomFrom(faker, jobLevels)
		case "Race / Ethnicity":
    		return randomFrom(faker, raceEthnicities)
		default:
            return faker.Name()
        }
		
    case "Date":
        return faker.Date().Format("01/02/2006")
    case "Numeric":
        return fmt.Sprintf("%.2f", faker.Float64Range(0, 100000))
    default:
        return ""
    }
}

const batchSize = 10000

func doWork(id int, jobs <-chan int, results chan<- [][]string, wg *sync.WaitGroup, cols []ColumnInfo, idx map[string]int) {
    defer wg.Done()
	faker := gofakeit.New(uint64(id))
    batch := make([][]string, 0, batchSize)
	for rowID := range jobs {
		batch = append(batch, generateRow(faker, cols, rowID, idx))
		if len(batch) == batchSize {
			results <- batch
			batch = make([][]string, 0, batchSize)
		}
	}
	if len(batch) > 0 {
		results <- batch
	}
}

// columnIndex maps ExcelColumnName to its position in a generated row, using
// the same skipColumn filtering as generateRow, so applyDependencies can find
// a column by name without caring where it landed after Custom Fields were
// dropped. Built once per run, not per row.
func columnIndex(cols []ColumnInfo) map[string]int {
    idx := make(map[string]int)
    i := 0
    for _, c := range cols {
        if skipColumn(c) { continue }
        idx[c.ExcelColumnName] = i
        i++
    }
    return idx
}

// applyDependencies fixes up fields on an already-generated row that depend
// on each other. generateVal stays pure and per-column; this is the one place
// a row's fields are allowed to see each other. Every lookup is guarded by
// `ok` so a schema that's missing one of these columns just skips that fix
// instead of panicking - same tolerance skipColumn already gives missing
// Custom Fields.
func applyDependencies(faker *gofakeit.Faker, vals []string, idx map[string]int) {
    // Active / Inactive Status -> Termination Reason, Termination Date
    if si, ok := idx["Active / Inactive Status"]; ok {
        active := vals[si] == "Active"
        if ri, ok := idx["Termination Reason"]; ok {
            if active {
                vals[ri] = ""
            } else if vals[ri] == "" {
                vals[ri] = randomFrom(faker, terminationReasons[1:]) // skip the blank entry
            }
        }
        if ti, ok := idx["Termination Date"]; ok && active {
            vals[ti] = ""
        }
    }

    // Hire Date must fall before Termination Date, when there is one
    if hi, ok := idx["Hire Date"]; ok {
        if ti, ok := idx["Termination Date"]; ok && vals[ti] != "" {
            hire, hireErr := time.Parse("01/02/2006", vals[hi])
            term, termErr := time.Parse("01/02/2006", vals[ti])
            if hireErr == nil && termErr == nil && !term.After(hire) {
                vals[ti] = faker.DateRange(hire.AddDate(0, 1, 0), time.Now()).Format("01/02/2006")
            }
        }
    }

    // Age must match Date of Birth
    if ai, ok := idx["Age"]; ok {
        if bi, ok := idx["Date of Birth"]; ok {
            if dob, err := time.Parse("01/02/2006", vals[bi]); err == nil {
                now := time.Now()
                age := now.Year() - dob.Year()
                if now.Month() < dob.Month() || (now.Month() == dob.Month() && now.Day() < dob.Day()) {
                    age--
                }
                vals[ai] = strconv.Itoa(age)
            }
        }
    }

    // Organization Level 4 must be a valid child of Organization Level 3
    if l3i, ok := idx["Organization Level 3"]; ok {
        if l4i, ok := idx["Organization Level 4"]; ok {
            if children, ok := orgLevel3Children[vals[l3i]]; ok {
                vals[l4i] = randomFrom(faker, children)
            }
        }
    }
}

func generateRow(faker *gofakeit.Faker, cols []ColumnInfo, rowID int, idx map[string]int) []string {
       vals := make([]string, 0, len(cols))
       for _, c := range cols {
           if skipColumn(c) { continue }
           vals = append(vals, generateVal(faker, c, rowID))
       }
       applyDependencies(faker, vals, idx)
       return vals
   }

func main() {
	start := time.Now()

	content, err := os.ReadFile("input.json")
	if err != nil {
		fmt.Println(err)
		return
	}
	var col []ColumnInfo

	err = json.Unmarshal(content, &col)
	if err != nil {
		fmt.Println(err)
		return
	}

	res := make(chan [][]string, runtime.NumCPU())
    jobs := make(chan int )

    var wg sync.WaitGroup
	numRecords := 2000000
	if len(os.Args) > 1 {
		if n, err := strconv.Atoi(os.Args[1]); err == nil {
			numRecords = n
		}
	}

    idx := columnIndex(col)
    for i := range runtime.NumCPU() {
        wg.Add(1)
        go doWork(i, jobs, res, &wg, col, idx)
    }

    go func() {
        wg.Wait()
        close(res)
    }()

    go func() {
    for j := 0; j < numRecords; j++ {
        jobs <- j
    }
    close(jobs)
}()

    file, err := os.Create("output.csv")
		if err != nil {
			fmt.Println(err)
			return
		}
	defer file.Close()
	var headers []string
	
	for _, c := range col {
		if skipColumn(c) {
			 continue
		}
		headers = append(headers, c.ExcelColumnName)
	}

	writer := csv.NewWriter(file)

	if err := writer.Write(headers); err != nil {
		fmt.Println(err)
		return
	}

	for batch := range res {
		for _, row := range batch {
			writer.Write(row)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("generated", numRecords, "records in", time.Since(start))
}
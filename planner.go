package main
 
import (
   "fmt"
   "log"
   "flag"
   "time"
   "errors"
   "os"
   "encoding/json"
)


var acceptableDateFormats = []string {
   "02.01.2006",
   "02:01:2006",
	"02/01/2006",
	"02-01-2006",
}

type event struct {
   Name string    `json:"name"`
   Date time.Time `json:"date"`
   Info string  `json:"info"`
}

type eventCalendar struct {
   Owner string   `json:"owner"`
   Events []event `json:"events"`
}


func parseDate(dateStr *string) (time.Time, error) {
   for _, format := range acceptableDateFormats {
      date, err := time.Parse(format, *dateStr)
      if err == nil {
         return date, nil
      }
   }
   return time.Time{}, errors.New("Date format is wrong, please use one of the following formats: dd.mm.yyyy  dd:mm:yyyy  dd/mm/yyyy")
}

func printEvents(calendar *eventCalendar) {
   fmt.Println("\n   Event Calendar for", calendar.Owner)
   fmt.Println("==================================================")
   
   if len(calendar.Events) == 0 {
      fmt.Println("No events yet! 🎉")
      return
   }
   
   for i, e := range calendar.Events {
      fmt.Printf("\n%d. %s\n", i+1, e.Name)
      fmt.Printf("      %s\n", e.Date.Format("02 Jan 2006"))
      fmt.Printf("     Info: %s\n", e.Info)
   }
   fmt.Println()
}

func ErrorHandler() {
   fmt.Println("Event Calendar Manager")
   fmt.Println("\nUsage:")
   fmt.Println("  go run hello.go -action=<action> -name=<name> -date=<date> [-info=<info>]")
   fmt.Println("\nActions:")
   fmt.Println("  add     - Add a new event")
   fmt.Println("  remove  - Remove an existing event")
   fmt.Println("  print   - Display all events")
   fmt.Println("\nFlags:")
   flag.PrintDefaults()
   fmt.Println("\nDate formats: dd.mm.yyyy, dd/mm/yyyy, dd-mm-yyyy, dd:mm:yyyy")
}
func main() {
   action := flag.String("action", "", "add, remove or print")
   name := flag.String("name", "", "name of the event")
   date := flag.String("date", "", "date of the event formats: dd.mm.yyyy  dd:mm:yyyy  dd/mm/yyyy dd-mm-yyyy")
   info := flag.String("info", "--", "info of the event")
   flag.Parse()

   args := flag.Args()

   if len(args) > 0 {
      action = &args[0]
      if len(args) > 1 {
         name = &args[1]
      }
      if len(args) > 2 {
         date = &args[2]
      }
      if len(args) > 3 {
         info = &args[3]
      }
   }

   var parsedDate time.Time
   var err error
   var username string
   var filePath string
   var eventsFile []byte
   var calendar eventCalendar
   var calendarJson []byte
   var file *os.File

   if *name == "" && *action != "print"{
      ErrorHandler()
      return
   }

   parsedDate, err = parseDate(date)
   if err != nil && *action != "print"{
      ErrorHandler()
      return
   }
   if *action != "add" && *action != "remove" && *action != "print" {
      ErrorHandler()
      return
   }

   fmt.Print("Username:")
   fmt.Scanln(&username)

   os.MkdirAll("data", 0755)
   filePath = "data/" + username + ".json"
   eventsFile, err = os.ReadFile(filePath)

   calendar.Owner = username
   if err == nil {
      json.Unmarshal(eventsFile, &calendar)
   }

   switch *action {
   case "add":
      found := false
      for _, event := range calendar.Events{
         if event.Name == *name && event.Date == parsedDate{
            found = true
            fmt.Println("Event with this name and date already exists")
            break
         }
      }
      if !found {
         newEvent := event{*name, parsedDate, *info}
         calendar.Events = append(calendar.Events, newEvent)
      }
   case "remove":
      found := false
      for index, event := range calendar.Events{
         if event.Name == *name && event.Date == parsedDate{
            calendar.Events = append(calendar.Events[:index], calendar.Events[index+1:]...)
            found = true
            fmt.Println("Event removed")
            break
         }
      }
      if !found {
         fmt.Println("Event not found")
      }
      
   case "print":
      printEvents(&calendar)
   }

   calendarJson, err = json.Marshal(calendar)
   if err != nil {
      log.Fatal(err)
   }

   file, err = os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
   if err != nil {
      log.Fatal(err)
   }

   file.Write(calendarJson)
   file.Close()

   return


}

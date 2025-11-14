package main
 
import (
   "fmt"
   "log"
   "time"
   "errors"
   "os"
   "encoding/json"
   "github.com/spf13/cobra"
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
   
}


func getUsersData(username *string) eventCalendar {
   fmt.Print("Username:")
   fmt.Scanln(username) 

   os.MkdirAll("data", 0755)
   filePath := "data/" + *username + ".json" 
   eventsFile, err := os.ReadFile(filePath)   

   var calendar eventCalendar
   calendar.Owner = *username  
   if err == nil {
      json.Unmarshal(eventsFile, &calendar)
   }

   return calendar
}


func saveUserData(calendar *eventCalendar, username string) {
   filePath := "data/" + username + ".json"
   calendarJson, err := json.Marshal(calendar)
   if err != nil {
      log.Fatal(err)
   }

   file, err := os.OpenFile(filePath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0644)
   if err != nil {
      log.Fatal(err)
   }

   file.Write(calendarJson)
   file.Close()
}



func main() {
   var name, date, info, username string

   rootCmd := &cobra.Command{
      Use:   "calendar",
      Short: "Event calendar manager",
   }

   addCmd := &cobra.Command{
      Use:   "add",
      Short: "add new event",
      Run:  func(cmd *cobra.Command, args []string) {
         calendar := getUsersData(&username)
         parsedDate, err := parseDate(&date)
         if err != nil {
               fmt.Println(err)
               return
         }
         
         found := false
         for _, event := range calendar.Events{
               if event.Name == name && event.Date == parsedDate{
                  found = true
                  fmt.Println("Event with this name and date already exists")
                  break
               }
         }
         if !found {
               newEvent := event{name, parsedDate, info}
               calendar.Events = append(calendar.Events, newEvent)
               saveUserData(&calendar, username) 
         }
         
         
      },
   }

   removeCmd := &cobra.Command{
      Use: "remove",
      Short: "remove event",
      Run:  func(cmd *cobra.Command, args []string) {
         calendar := getUsersData(&username)
         parsedDate, err := parseDate(&date)
         if err != nil {
               fmt.Println(err)
               return
         }

         found := false
         for index, event := range calendar.Events{
            if event.Name == name && event.Date == parsedDate{
               calendar.Events = append(calendar.Events[:index], calendar.Events[index+1:]...)
               found = true
               fmt.Println("Event removed")
               break
            }
         }
         if !found {
            fmt.Println("Event not found")
         } else {
            saveUserData(&calendar, username) 
         }
         
      },
   }

   printCmd := &cobra.Command{
      Use: "print",
      Short: "print all events",
      Run:  func(cmd *cobra.Command, args []string) {
         calendar := getUsersData(&username)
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
      },
   }


   addCmd.Flags().StringVarP(&name, "name", "n", "", "Event name (required)")
   addCmd.Flags().StringVarP(&date, "date", "d", "", "Event date (required)")
   addCmd.Flags().StringVarP(&info, "info", "i", "", "Event info")
   addCmd.MarkFlagRequired("name")
   addCmd.MarkFlagRequired("date")

   removeCmd.Flags().StringVarP(&name, "name", "n", "", "Event name (required)")
   removeCmd.Flags().StringVarP(&date, "date", "d", "", "Event date (required)")
   removeCmd.MarkFlagRequired("name")
   removeCmd.MarkFlagRequired("date")

   rootCmd.AddCommand(addCmd)
   rootCmd.AddCommand(removeCmd)
   rootCmd.AddCommand(printCmd)

   rootCmd.Execute()

}

package greetings

import (
    "errors"
    "fmt"
    "math/rand"
)

// Hello returns a greeting for the named person.
func Hello(name string) (string, error) {
    // If no name was given, return an error with a message.
    if name == "" {
        return "", errors.New("empty name")
    }

    // If a name was received, return a value that embeds the name
    // in a greeting message.
    message := fmt.Sprintf(randomFormat(), name)
    // message := fmt.Sprintf(randomFormat(), "") // Break the func for test demonstration
    return message, nil
}

// Hellos returns a map that assocs ea. of the named people with a greeting
func Hellos(names []string) (map[string]string, error) {
    // A map to assoc names with messages.
    messages := make(map[string]string)
    // Lopp thru the received slice of names
    // call the hello func to get a msg for ea. name
    for _, name := range names{
        message, err := Hello(name)
        if err != nil {
            return nil, err
        }
        // In the map, associate the retrieved message w/ the name
        messages[name] = message
    }
    return messages, nil
}
func randomFormat() string {
    // A slice of message formats
    formats := []string{
        "Hi %v. Welcome!",
        "Great to see you, %v!",
        "Hail, %v! Well met!",
    }
    

    //return the random message using an rand index
    return formats[rand.Intn(len(formats))]
}
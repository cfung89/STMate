Feature: Query Accessibility Information of a Station

As an STMate user with accessibility needs, 
I would like to view the accessibility information of a metro station 
So that I can know in advance whether the station is suitable for people with special needs and plan my trip accordingly.

Scenario: User Requests Accessibility Information for a Station With Elevator Access (Normal Flow)

Given the user is on the main page of STMate website 
When the user clicks on station "McGill" from the dropdown
Then the following message is displayed: 
"This station has elevator access"

Scenario: User Requests Accessibility Information for a Station With No Elevator Access (Alternate Flow)

Given the user is on the main page of STMate website 
When the user clicks on station "Beaubien" from the dropdown
Then the following message is displayed: 
"This station has no elevator access"

Scenario: User Requests Accessibility Information for a Station with Unavailable Data (Error Flow)

Given the user is on the main page of STMate website 
When the user clicks on station "Snowdon" from the dropdown
Then the following message is displayed: 
"An error has occured, unavailable to get accessibility information"


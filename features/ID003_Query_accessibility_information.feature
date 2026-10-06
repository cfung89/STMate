Feature: Query Accessibility Information of a Station

As an STMate user with accessibility needs, 
I would like to view the accessibility information of a metro station 
So that I can know in advance whether the station is suitable for people with special needs and plan my trip accordingly.

Scenario: User Requests Accessibility Information for a Station With Elevator and Escalator Access In Both Directions (Normal Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Berri-Uqam" 
Then the following message is displayed: "This station has elevator and escalator going up and down access"


Scenario: User Requests Accessibility Information for a Station With Elevator Access Only (Alternate Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Jolicoeur"
Then the following message is displayed: "This station has elevator access only"


Scenario: User Requests Accessibility Information for a Station With Elevator and Escalator Access Going Up (Alternate Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Pie-IX"
Then the following message is displayed: "This station has elevator and escalator going up access"


Scenario: User Requests Accessibility Information for a Station With No Elevator and Escalator Access In Both Directions (Alternate Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Peel"
Then the following message is displayed: "This station has escalator access going up and down and no elevator"


Scenario: User Requests Accessibility Information for a Station With No Elevator and Escalator Access Going Up (Alternate Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Saint-Laurent"
Then the following message is displayed: "This station has escalator access going up and no elevator"


Scenario: User Requests Accessibility Information for a Station With No Elevator Access and No Escalator Access (Alternate Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Jean-Drapeau"
Then the following message is displayed: "This station has no elevator and no escalator access"


Scenario: User Requests Accessibility Information for a Station with Unavailable Data (Error Flow)

Given user "John" is logged in to STMate
When the user requests the accessibility information of the station "Snowdon"
Then the following message is displayed: "An error has occured, unavailable to get accessibility information for this station"

Scenario: Unauthorized User requests Accessibility Information for a Station (Error Flow)

Given user is not logged in to STMate
When user requests the accessibility information of the station "Berri-Uqam"
Then the error "Unauthorized request for unauthenticated user." shall be raised.
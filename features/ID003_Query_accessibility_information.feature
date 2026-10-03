Feature: Query accessibility information of a station

As an STM user with accessibility needs, 
I would like to view the accessibility information of a metro station 
So that I can know in advance whether the station is suitable for people with needs and plan my trip accordingly.


Based on the rubric :

we need normal flow , alternate flow and error flow so we would need to 
brainstorm about all possible scenarios and egde cases 


Some general ideas for now that need to be validated against the api: 

Scenario Outline: View accessibility information of an accessible station (Normal Flow)

Scenario Outline: View accessibility information of a non-accessible station (Normal Flow)

Scenario Outline: View accessibility information of station with unavailable data (Error Flow)

Scenario Outline: View accessibility information of station that does not exist (Error Flow)



what could be the alternative flows ?

example : stations wiht accessibility but out of service ?
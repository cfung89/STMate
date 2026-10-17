@ID005 @SprintA
Feature: User login
As a registered STMate user,
I would like to login into the STMate user system,
So that I can access the user utilities of STMate

  Background:
    Given a new user
    And the user is not logged in
    And the following registered users exist in the STMate system:
      |username       |email              |password     |
      |Haze           |haze@osic.net      |iLoveRem123  |
      |Lash           |lash@lash.com      |iHateBebop123|
  
  
  Scenario Outline: New user successfully logs in with an email address (Normal Flow)
    When the user attempts to log in with the email address <email> and the password <user_password>
    And <email> exists
    And <user_password> matches the password for <email>
    Then the system succeeds with message <message>
  
    Examples:
      |email          |user_password      |message              |
      |haze@osic.net  |iLoveRem123        |User is now logged in|
      |lash@lash.com  |iHateBebop123      |User is now logged in|
  
  Scenario Outline: New user attempts to log in with a unregistered email address (Error Flow)
    When the user attempts to log in with the email address <email> and the password <user_password>
    And <email> does not exist
    Then the error <message> shall be raised
  
    Examples:
      |email              |user_password      |message                                  |
      |celeste@circus.net |girlypop123        |The account email or password is invalid.|
  

  Scenario Outline: New user attempts to log in with an incorrect password (Error Flow)
    When the user attempts to log in with the email address <email> and the password <user_password>
    And <identifier> exists
    And <user_password> does not match the password for <identifier>
    Then the error <message> shall be raised
    And the user remains logged out
  
    Examples:
      |email         | user_password | message                                     |
      |lash@lash.com | wrongPass123  | The account email or password is invalid.   |
  
  Scenario Outline: New user attempts to log in with an empty email field (Error Flow)
    When the user attempts to log in with the email address <email> and the password <user_password>
    And the <email> field is empty
    Then the error <message> shall be raised
    And the user remains logged out
  
    Examples:
      |email     |user_password|message                         |
      |          |iLoveRem123  |Please enter your email.     |
  
  Scenario Outline: New user attempts to log in with an empty password field (Error Flow)
    When the user attempts to log in with the <identifier_type> <identifier> and the password <user_password>
    And <email> exists
    And the password field is empty
    Then the error <message> shall be raised
    And the user remains logged out
  
    Examples:
      | email         |user_password|message                    |
      | haze@osic.net |             |Please enter your password.|

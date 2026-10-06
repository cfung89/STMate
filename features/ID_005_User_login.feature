@ID002 @SprintA
Feature: User login

As a registered STMate user,
I would like login into the STMate user system,
So that I can access the user utilies of STMate

Background:
    Given a new user
        And the user is not logged in
        And the following registered users exist in the STMate system:
            |username       |email              |password     |
            |Haze           |haze@osic.net      |iLoveRem123  |
            |Lash           |lash@lash.com      |iHateBebop123|


Scenario Outline: New user successfully logs in with a username (Normal Flow)
    When the user attempts to log in with the username "<user_name>" and the password "<user_password>"
    And "<user_name>" exists
    And "<user_password>" matches the password for "<user_name>"
    Then success message "<message>" is displayed
        Examples:
            |user_name      |user_password      |message              |
            |Haze           |iLoveRem123        |User is now logged in|
            |Lash           |iHateBebop123      |User is now logged in|

Scenario Outline: New user successfully logs in with an email address (Alternate Flow)
    When the user attempts to log in with the email address "<email>" and the password "<user_password>"
    And "<email>" exists
    And "<user_password>" matches the password for "<email>"
    Then success message "<message>" is displayed
        Examples:
            |email          |user_password      |message              |
            |haze@osic.net  |iLoveRem123        |User is now logged in|
            |lash@lash.com  |iHateBebop123      |User is now logged in|

Scenario Outline: New user attempts to log in with a unregistered email address (Error Flow)
    When the user attempts to log in with the email address "<email>" and the password "<user_password>"
    And "<email>" does not exist
    Then the error message "<message>" is displayed
        Examples:
            |email              |user_password      |message                                  |
            |celeste@circus.net |girlypop123        |The account email or password is invalid.|

Scenario Outline: New user attempts to log in with a unregistered username (Error Flow)
    When the user attempts to log in with the username "<user_name>" and the password "<user_password>"
    And "<user_name>" does not exist
    Then error message "<message>" is displayed
        Examples:
            |user_name   |user_password      |message                                     |
            |Celeste     |girlypop123        |The account username or password is invalid.|

Scenario Outline: New user attempts to log in with an incorrect password (Error Flow)
    When the user attempts to log in with the <identifier_type> "<identifier>" and the password "<user_password>"
    And "<identifier>" exists
    And "<user_password>" does not match the password for "<identifier>"
    Then the error message "<message>" is displayed
    And the user remains logged out
        Examples:
            |identifier_type|identifier    |user_password|message                                     |
            |username       |Haze          |wrongPass123 |The account username or password is invalid.|
            |email address  |lash@lash.com |wrongPass123 |The account email or password is invalid.   |

Scenario Outline: New user attempts to log in with an empty username or email field (Error Flow)
    When the user attempts to log in with the <identifier_type> "<identifier>" and the password "<user_password>"
    And the <identifier_type> field is empty
    Then the error message "<message>" is displayed
    And the user remains logged out
        Examples:
            |identifier_type|identifier|user_password|message                         |
            |username       |          |iLoveRem123  |Please enter your username.     |
            |email address  |          |iHateBebop123|Please enter your email address.|

Scenario Outline: New user attempts to log in with an empty password field (Error Flow)
    When the user attempts to log in with the <identifier_type> "<identifier>" and the password "<user_password>"
    And "<identifier>" exists
    And the password field is empty
    Then the error message "<message>" is displayed
    And the user remains logged out
        Examples:
            |identifier_type|identifier   |user_password|message                    |
            |username       |Haze         |             |Please enter your password.|
            |email address  |lash@lash.com|             |Please enter your password.|

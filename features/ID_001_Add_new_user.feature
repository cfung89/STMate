@ID001 @SprintA
Feature: Add new user to STMate system
  As a new STMate user,
  I would like to register as a user of the STMate user system
  So that I can access the user utilities of STMate

  Scenario Outline: New user registers as user (Normal Flow)
    Given a new user
    When the user attempts to register with name <user_name> and email <user_email> and password <user_password>
    Then the system succeeds with message <message>
    And the user account is successfully created

    Examples:
    | user_name        | user_email            | user_password      | message                         |
    | "Gintoki Sakata" | "sakagin@gintama.edo" | "iLuvDesserts1010" | "Account created successfully!" |

  Scenario Outline: New user with duplicate name registers as user (Normal Flow)
    Given a new user
    And the following registered users exist in the STMate system:
      | username | email                 | password           |
      | "Kagura" | "sakagin@gintama.edo" | "iLuvDesserts1010" |
    When the user attempts to register with name <user_name> and email <user_email> and password <user_password>
    Then the system succeeds with message <message>
    And the user account is successfully created

    Examples:
      | user_name | user_email            | user_password  | message                         |
      | "Kagura"  | "kagura@gintama.edo"  | "iLuvRice1103" | "Account created successfully!" |

  Scenario Outline: New user with duplicate email attempts to register as user (Error Flow)
    Given a new user
    And the following registered users exist in the STMate system:
      | username         | email                    | password           |
      | "Gintoki Sakata" | "otsufanboy@gintama.edo" | "iLuvDesserts1010" |
    When the user attempts to register with name <user_name> and email <user_email> and password <user_password>
    Then the error <error> shall be raised
    And the user account is not created

    Examples:
      | user_name           | user_email               | user_password  | error                                                                   |
      | "Shinpachi Shimura" | "otsufanboy@gintama.edo" | "iLuvOtsu0812" | "Error: user with this email already exist. Please change your email."  |

  Scenario Outline: New user with invalid email attempts to register as user (Error Flow)
    Given a new user
    When the new user attempts to register with name <user_name> and email <user_email> and password <user_password>
    Then the error <error> shall be raised
    And the user account is not created

    Examples:
      | user_name        | user_email             | user_password      | error                                                  |
      | "Gintoki Sakata" | "sakagin@gintama"      | "iLuvDesserts1010" | "Error: email is not valid. Please change your email." |
      | "Gintoki Sakata" | "sakagin.gintama"      | "iLuvDesserts1010" | "Error: email is not valid. Please change your email." |
      | "Gintoki Sakata" | "sakagin@gintama.edo." | "iLuvDesserts1010" | "Error: email is not valid. Please change your email." |
      | "Gintoki Sakata" | "saka,gin@gintama.edo" | "iLuvDesserts1010" | "Error: email is not valid. Please change your email." |

  Scenario Outline: New user with invalid password attempts to register as user (Error Flow)
    Given a new user
    When the new user attempts to register with name <user_name> and email <user_email> and password <user_password>
    Then the error <error> shall be raised
    And the user account is not created

    Examples:
      | user_name        | user_email            | user_password      | error                                                                                                             |
      | "Gintoki Sakata" | "sakagin@gintama.edo" | "iLuvDesserts"     | "Error: password must contain at least 1 numerical number. Please change your password."                          |
      | "Gintoki Sakata" | "sakagin@gintama.edo" | "iluvdesserts1010" | "Error: password must contain at least 1 capitalized letter. Please change your password."                        |
      | "Gintoki Sakata" | "sakagin@gintama.edo" | "1010101010"       | "Error: password must contain at least 1 lowercase letter and 1 capitalized letter. Please change your password." |
      | "Gintoki Sakata" | "sakagin@gintama.edo" | "iLuv10"           | "Error: password must contain at least 8 characters. Please change your password."                                |


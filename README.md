# go-aws-event-notifier
Event-driven rule processing system built in Go using AWS SQS, SNS, and DynamoDB with a decoupled API and worker architecture.

-----------------------------------------------------------------------------------------------------------------------------------------------
📌 Overview

This project is an event-driven rule processing system built in Go using AWS services.

It consists of two independent subsystems:

API Service – Receives rule and event requests

Worker Service – Consumes events asynchronously and triggers notifications

The system uses Amazon SQS for decoupled communication and Amazon SNS for notifications. Rule persistence supports both in-memory storage and DynamoDB using the repository pattern.

---------------------------------------------------------------------------------------------------------------------------------------------
🏗 Architecture

Client → API Service → SQS → Worker Service → SNS
                              ↓
                           Rule Repository
                      (In-Memory / DynamoDB)

                      
Key Characteristics:

Event-driven architecture

Decoupled API and worker

Pluggable repository implementation

Asynchronous processing via SQS

Notification publishing via SNS

Clean separation of concerns

----------------------------------------------------------------------------------------------------------------------------------------------
⚙️ Tech Stack

Language: Go

Queue: Amazon SQS

Notifications: Amazon SNS

Database: Amazon DynamoDB

Architecture Pattern: Repository Pattern

Design Style: Event-Driven / Decoupled Microservices

----------------------------------------------------------------------------------------------------------------------------------------------

🚀 Features

Create rules based on metric thresholds

Publish events via API

Asynchronous event processing

Automatic rule evaluation

SNS-based notifications

Swappable database layer (in-memory or DynamoDB)

----------------------------------------------------------------------------------------------------------------------------------------------

🧠 Design Decisions

SQS used to decouple request handling from processing logic

Repository pattern implemented to allow flexible persistence

Worker runs independently to enable horizontal scaling

Clear separation between transport layer, service layer, and repository layer

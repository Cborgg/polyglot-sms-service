package com.sms.sender.controller;

import com.sms.sender.dto.SmsRequest;
import com.sms.sender.dto.SmsResponse;
import com.sms.sender.exception.UserBlockedException;
import com.sms.sender.service.SmsService;
import jakarta.validation.Valid;
import lombok.extern.slf4j.Slf4j;
import org.springframework.http.HttpStatus;
import org.springframework.http.ResponseEntity;
import org.springframework.web.bind.annotation.*;

@Slf4j
@RestController
@RequestMapping("/v1/sms")
public class SmsController {

    private final SmsService smsService;

    public SmsController(SmsService smsService) {
        this.smsService = smsService;
    }

    @PostMapping("/send")
    public ResponseEntity sendSms(@Valid @RequestBody SmsRequest request) {
        try {
            SmsResponse response = smsService.sendSms(request);
            return ResponseEntity.ok(response);
        } catch (UserBlockedException e) {
            log.error("User blocked: {}", e.getMessage());
            return ResponseEntity.status(HttpStatus.FORBIDDEN)
                    .body(SmsResponse.builder()
                            .status("BLOCKED")
                            .message(e.getMessage())
                            .timestamp(System.currentTimeMillis())
                            .build());
        } catch (Exception e) {
            log.error("Error sending SMS", e);
            return ResponseEntity.status(HttpStatus.INTERNAL_SERVER_ERROR)
                    .body(SmsResponse.builder()
                            .status("ERROR")
                            .message("Failed to send SMS: " + e.getMessage())
                            .timestamp(System.currentTimeMillis())
                            .build());
        }
    }
}
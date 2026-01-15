package com.sms.sender.service;

import com.sms.sender.dto.SmsEvent;
import com.sms.sender.dto.SmsRequest;
import com.sms.sender.dto.SmsResponse;
import com.sms.sender.exception.SmsException;
import com.sms.sender.exception.UserBlockedException;
import lombok.extern.slf4j.Slf4j;
import org.springframework.beans.factory.annotation.Value;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.kafka.core.KafkaTemplate;
import org.springframework.stereotype.Service;

import java.util.Random;
import java.util.UUID;

@Slf4j
@Service
public class SmsServiceImpl implements SmsService {

    private final RedisTemplate redisTemplate;
    private final KafkaTemplate kafkaTemplate;
    private final Random random = new Random();

    @Value("${sms.kafka.topic}")
    private String smsTopic;

    public SmsServiceImpl(RedisTemplate redisTemplate,
                          KafkaTemplate kafkaTemplate) {
        this.redisTemplate = redisTemplate;
        this.kafkaTemplate = kafkaTemplate;
    }

    @Override
    public SmsResponse sendSms(SmsRequest request) {
        log.info("Received SMS request for phone: {}", request.getPhoneNumber());
        
        // Check if user is blocked
        if (isUserBlocked(request.getPhoneNumber())) {
            log.warn("User {} is blocked", request.getPhoneNumber());
            throw new UserBlockedException("User is blocked from receiving SMS");
        }
        
        // Generate message ID
        String messageId = UUID.randomUUID().toString();
        
        // Mock 3rd party vendor API call
        String vendorStatus = callThirdPartyVendor(request);
        
        // Create SMS event
        SmsEvent event = SmsEvent.builder()
                .messageId(messageId)
                .userId(request.getUserId())
                .phoneNumber(request.getPhoneNumber())
                .message(request.getMessage())
                .status(vendorStatus)
                .timestamp(System.currentTimeMillis())
                .vendorResponse("Mocked vendor response")
                .build();
        
        // Send event to Kafka
        try {
            kafkaTemplate.send(smsTopic, messageId, event);
            log.info("SMS event sent to Kafka for messageId: {}", messageId);
        } catch (Exception e) {
            log.error("Failed to send event to Kafka", e);
            throw new SmsException("Failed to publish SMS event", e);
        }
        
        // Return response
        return SmsResponse.builder()
                .status(vendorStatus)
                .message("SMS " + (vendorStatus.equals("SUCCESS") ? "sent successfully" : "failed"))
                .messageId(messageId)
                .timestamp(System.currentTimeMillis())
                .build();
    }
    
    private boolean isUserBlocked(String phoneNumber) {
        String key = "blocked:user:" + phoneNumber;
        Boolean isBlocked = redisTemplate.hasKey(key);
        return Boolean.TRUE.equals(isBlocked);
    }
    
    private String callThirdPartyVendor(SmsRequest request) {
        // Mock 3rd party API call
        // Randomly return SUCCESS or FAIL for demonstration
        log.info("Calling 3rd party vendor API (mocked)");
        
        try {
            Thread.sleep(100); // Simulate API call latency
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
        }
        
        // 80% success rate
        return random.nextInt(100) < 80 ? "SUCCESS" : "FAIL";
    }
}
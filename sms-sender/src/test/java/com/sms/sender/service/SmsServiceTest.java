package com.sms.sender.service;

import com.sms.sender.dto.SmsEvent;
import com.sms.sender.dto.SmsRequest;
import com.sms.sender.dto.SmsResponse;
import com.sms.sender.exception.UserBlockedException;
import org.junit.jupiter.api.BeforeEach;
import org.junit.jupiter.api.Test;
import org.junit.jupiter.api.extension.ExtendWith;
import org.mockito.Mock;
import org.mockito.junit.jupiter.MockitoExtension;
import org.springframework.data.redis.core.RedisTemplate;
import org.springframework.kafka.core.KafkaTemplate;

import static org.junit.jupiter.api.Assertions.*;
import static org.mockito.ArgumentMatchers.*;
import static org.mockito.Mockito.*;

@ExtendWith(MockitoExtension.class)
class SmsServiceTest {

    @Mock
    private RedisTemplate redisTemplate;

    @Mock
    private KafkaTemplate kafkaTemplate;

    private SmsServiceImpl smsService;

    @BeforeEach
    void setUp() {
        smsService = new SmsServiceImpl(redisTemplate, kafkaTemplate);
    }

    @Test
    void sendSms_Success() {
        SmsRequest request = new SmsRequest("+1234567890", "Test message", "user123");
        when(redisTemplate.hasKey(anyString())).thenReturn(false);

        SmsResponse response = smsService.sendSms(request);

        assertNotNull(response);
        assertNotNull(response.getMessageId());
        assertTrue(response.getStatus().equals("SUCCESS") || response.getStatus().equals("FAIL"));
        verify(kafkaTemplate, times(1)).send(anyString(), anyString(), any(SmsEvent.class));
    }

    @Test
    void sendSms_UserBlocked_ThrowsException() {
        SmsRequest request = new SmsRequest("+1234567890", "Test message", "user123");
        when(redisTemplate.hasKey(anyString())).thenReturn(true);

        assertThrows(UserBlockedException.class, () -> smsService.sendSms(request));
        verify(kafkaTemplate, never()).send(anyString(), anyString(), any(SmsEvent.class));
    }
}